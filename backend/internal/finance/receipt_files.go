package finance

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"unicode/utf8"

	"github.com/chetansinghsajwan/odyssey/backend/internal/dbx"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/chetansinghsajwan/odyssey/backend/internal/receipts"
)

// maxFileNameLen is the longest receipt file name kept, in characters.
const maxFileNameLen = 255

// ReceiptFile is a stored receipt with its bytes, for a download.
type ReceiptFile struct {
	// Receipt describes the file.
	Receipt

	// Content is the stored bytes. The caller closes it.
	Content io.ReadCloser
}

// PutReceipt attaches a receipt to a transaction, replacing the one it has. The bytes are read
// from the source, checked for size and sniffed for their real type, then saved under a new
// generated key. The file name is kept as text only and never reaches the disk.
func (s *Service) PutReceipt(ctx context.Context, workspaceID, transactionID uuid.UUID, fileName string, source io.Reader) (Transaction, error) {
	fileName = strings.TrimSpace(fileName)
	if fileName == "" {
		return Transaction{}, invalid("The receipt needs a file name.")
	}

	if utf8.RuneCountInString(fileName) > maxFileNameLen {
		return Transaction{}, invalid("The file name is longer than %d characters.", maxFileNameLen)
	}

	_, err := s.GetTransaction(ctx, workspaceID, transactionID)
	if err != nil {
		return Transaction{}, err
	}

	file, err := receipts.Read(source)
	if errors.Is(err, receipts.ErrTooLarge) || errors.Is(err, receipts.ErrUnsupportedType) || errors.Is(err, receipts.ErrEmpty) {
		return Transaction{}, invalid("%s.", capitalize(err.Error()))
	}

	if err != nil {
		return Transaction{}, err
	}

	key, err := uuid.NewV7()
	if err != nil {
		return Transaction{}, fmt.Errorf("make a receipt key: %w", err)
	}

	err = s.receipts.Save(ctx, key, file.Content)
	if err != nil {
		return Transaction{}, err
	}

	replaced, err := s.replaceReceiptRow(ctx, workspaceID, transactionID, key, fileName, file)
	if err != nil {
		// The new file has no row, so nothing would ever remove it.
		s.removeReceiptFiles(ctx, []uuid.UUID{key})

		return Transaction{}, err
	}

	s.removeReceiptFiles(ctx, replaced)

	return s.GetTransaction(ctx, workspaceID, transactionID)
}

// replaceReceiptRow soft-deletes the receipt row a transaction has and inserts the new one under
// the key, in one database transaction. It first locks the transaction row, so two uploads for
// one transaction run one after the other and a deleted transaction is found inside the
// transaction. It returns the keys of the replaced rows, whose files the caller removes.
func (s *Service) replaceReceiptRow(ctx context.Context, workspaceID, transactionID, key uuid.UUID, fileName string, file receipts.File) ([]uuid.UUID, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin the receipt replace: %w", err)
	}

	// Rolling back after a commit is a no-op, so this only cleans up when an error returns early.
	defer func() { _ = tx.Rollback(ctx) }()

	var locked uuid.UUID

	err = tx.QueryRow(ctx,
		`SELECT id FROM transactions WHERE id = $1 AND workspace_id = $2 AND deleted_at IS NULL FOR UPDATE`,
		transactionID, workspaceID,
	).Scan(&locked)
	if dbx.IsNoRows(err) {
		return nil, notFound("The transaction does not exist.")
	}

	if err != nil {
		return nil, fmt.Errorf("lock the transaction: %w", err)
	}

	rows, err := tx.Query(ctx,
		`UPDATE receipts SET deleted_at = now()
		WHERE transaction_id = $1 AND deleted_at IS NULL RETURNING id`,
		transactionID,
	)
	if err != nil {
		return nil, fmt.Errorf("remove the old receipt: %w", err)
	}

	replaced, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return nil, fmt.Errorf("read the old receipt: %w", err)
	}

	_, err = tx.Exec(ctx,
		`INSERT INTO receipts (id, workspace_id, transaction_id, file_name, content_type, size_bytes)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		key, workspaceID, transactionID, fileName, file.ContentType, len(file.Content),
	)
	if dbx.IsUniqueViolation(err) {
		return nil, conflict("The receipt of this transaction was changed by someone else. Try again.")
	}

	if err != nil {
		return nil, fmt.Errorf("insert the receipt: %w", err)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return nil, fmt.Errorf("commit the receipt replace: %w", err)
	}

	return replaced, nil
}

// GetReceipt returns the receipt of a transaction with its bytes.
func (s *Service) GetReceipt(ctx context.Context, workspaceID, transactionID uuid.UUID) (ReceiptFile, error) {
	var (
		key     uuid.UUID
		receipt Receipt
	)

	err := s.pool.QueryRow(ctx,
		`SELECT id, file_name, content_type, size_bytes FROM receipts
		WHERE transaction_id = $1 AND workspace_id = $2 AND deleted_at IS NULL`,
		transactionID, workspaceID,
	).Scan(&key, &receipt.FileName, &receipt.ContentType, &receipt.SizeBytes)
	if dbx.IsNoRows(err) {
		return ReceiptFile{}, notFound("The transaction has no receipt.")
	}

	if err != nil {
		return ReceiptFile{}, fmt.Errorf("get the receipt: %w", err)
	}

	content, err := s.receipts.Open(ctx, key)
	if err != nil {
		return ReceiptFile{}, fmt.Errorf("open the file of receipt %s: %w", key, err)
	}

	return ReceiptFile{Receipt: receipt, Content: content}, nil
}

// DeleteReceipt removes the receipt of a transaction, file included.
func (s *Service) DeleteReceipt(ctx context.Context, workspaceID, transactionID uuid.UUID) error {
	rows, err := s.pool.Query(ctx,
		`UPDATE receipts SET deleted_at = now()
		WHERE transaction_id = $1 AND workspace_id = $2 AND deleted_at IS NULL RETURNING id`,
		transactionID, workspaceID,
	)
	if err != nil {
		return fmt.Errorf("delete the receipt: %w", err)
	}

	keys, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return fmt.Errorf("read the deleted receipt: %w", err)
	}

	if len(keys) == 0 {
		return notFound("The transaction has no receipt.")
	}

	s.removeReceiptFiles(ctx, keys)

	return nil
}

// LiveReceiptKeys returns the keys of the receipts that have a live row, for the sweep of the
// files that no row points at.
func (s *Service) LiveReceiptKeys(ctx context.Context) (map[uuid.UUID]bool, error) {
	rows, err := s.pool.Query(ctx, `SELECT id FROM receipts WHERE deleted_at IS NULL`)
	if err != nil {
		return nil, fmt.Errorf("list the live receipts: %w", err)
	}

	keys, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return nil, fmt.Errorf("read the live receipts: %w", err)
	}

	live := make(map[uuid.UUID]bool, len(keys))
	for _, key := range keys {
		live[key] = true
	}

	return live, nil
}

// removeReceiptFiles deletes the files of receipts whose rows are already gone. A failure is
// logged and not returned: the user's change has happened, and a file left behind is only wasted
// space that no row points at.
func (s *Service) removeReceiptFiles(ctx context.Context, keys []uuid.UUID) {
	for _, key := range keys {
		err := s.receipts.Delete(ctx, key)
		if err != nil {
			slog.Error("remove a receipt file", "key", key, "error", err)
		}
	}
}

// capitalize upper-cases the first letter of a sentence.
func capitalize(text string) string {
	if text == "" {
		return text
	}

	first, size := utf8.DecodeRuneInString(text)

	return strings.ToUpper(string(first)) + text[size:]
}
