package finance

import (
	"context"
	"fmt"
	"time"

	"github.com/chetansinghsajwan/odyssey/backend/internal/dbx"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// CreateTransaction adds a transaction to the workspace. With a repeat it also makes a recurring
// rule whose first due date follows the transaction's date, and links the two.
func (s *Service) CreateTransaction(ctx context.Context, workspaceID uuid.UUID, in TransactionInput) (Transaction, error) {
	in.ExpectedUpdatedAt = nil

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Transaction{}, fmt.Errorf("begin the transaction insert: %w", err)
	}

	// Rolling back after a commit is a no-op, so this only cleans up when an error returns early.
	defer func() { _ = tx.Rollback(ctx) }()

	in, err = checkTransactionInput(ctx, tx, workspaceID, in)
	if err != nil {
		return Transaction{}, err
	}

	var ruleID *uuid.UUID

	if in.Repeat != "" {
		id, err := insertRule(ctx, tx, workspaceID, in)
		if err != nil {
			return Transaction{}, err
		}

		ruleID = &id
	}

	var transactionID uuid.UUID

	err = tx.QueryRow(ctx,
		`INSERT INTO transactions (workspace_id, kind, amount_minor, occurred_on, account_id,
			to_account_id, category_id, project_id, payee, note, recurring_rule_id)
		VALUES ($1, $2::transaction_kind, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id`,
		workspaceID, in.Kind, in.AmountMinor, in.OccurredOn, in.AccountID, in.ToAccountID,
		in.CategoryID, in.ProjectID, in.Payee, in.Note, ruleID,
	).Scan(&transactionID)
	if err != nil {
		return Transaction{}, fmt.Errorf("insert the transaction: %w", err)
	}

	err = setTags(ctx, tx, transactionTags, transactionID, in.TagIDs)
	if err != nil {
		return Transaction{}, err
	}

	err = tx.Commit(ctx)
	if err != nil {
		return Transaction{}, fmt.Errorf("commit the transaction insert: %w", err)
	}

	return s.GetTransaction(ctx, workspaceID, transactionID)
}

// UpdateTransaction replaces all of a transaction's fields. The repeat is ignored: a recurring
// rule is changed through its own operations, and the transaction keeps its link to the rule and
// its receipt. When the input has ExpectedUpdatedAt and the stored UpdatedAt differs, someone
// else changed the transaction first: it returns a conflict error and changes nothing.
func (s *Service) UpdateTransaction(ctx context.Context, workspaceID, transactionID uuid.UUID, in TransactionInput) (Transaction, error) {
	in.Repeat = ""

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Transaction{}, fmt.Errorf("begin the transaction update: %w", err)
	}

	// Rolling back after a commit is a no-op, so this only cleans up when an error returns early.
	defer func() { _ = tx.Rollback(ctx) }()

	// The project is locked before the transaction's row, as every writer does, so deleting the
	// project, which locks the project and then the rows that use it, cannot deadlock with this.
	err = checkProject(ctx, tx, workspaceID, in.ProjectID)
	if err != nil {
		return Transaction{}, err
	}

	if in.ExpectedUpdatedAt != nil {
		err = checkNotChanged(ctx, tx, workspaceID, transactionID, *in.ExpectedUpdatedAt)
		if err != nil {
			return Transaction{}, err
		}
	}

	in, err = checkTransactionInput(ctx, tx, workspaceID, in)
	if err != nil {
		return Transaction{}, err
	}

	err = updateTransactionRow(ctx, tx, workspaceID, transactionID, in)
	if err != nil {
		return Transaction{}, err
	}

	err = tx.Commit(ctx)
	if err != nil {
		return Transaction{}, fmt.Errorf("commit the transaction update: %w", err)
	}

	return s.GetTransaction(ctx, workspaceID, transactionID)
}

// checkNotChanged locks a transaction's row until the database transaction ends and returns a
// conflict error when its UpdatedAt is not the expected one. The database keeps microseconds, so
// both sides are compared at that precision.
func checkNotChanged(ctx context.Context, tx pgx.Tx, workspaceID, transactionID uuid.UUID, expected time.Time) error {
	var stored time.Time

	err := tx.QueryRow(ctx,
		`SELECT updated_at FROM transactions
		WHERE id = $1 AND workspace_id = $2 AND deleted_at IS NULL
		FOR UPDATE`,
		transactionID, workspaceID,
	).Scan(&stored)
	if dbx.IsNoRows(err) {
		return notFound("The transaction does not exist.")
	}

	if err != nil {
		return fmt.Errorf("lock the transaction: %w", err)
	}

	if !stored.Truncate(time.Microsecond).Equal(expected.Truncate(time.Microsecond)) {
		return conflict("The transaction was changed by someone else. Reload it and try again.")
	}

	return nil
}

// updateTransactionRow writes a checked transaction input, with its tags, over the transaction's
// row inside the database transaction. It leaves the recurring rule link and the receipt alone.
// UpdateTransaction and the bulk update share it, so both write a transaction the same way.
func updateTransactionRow(ctx context.Context, tx pgx.Tx, workspaceID, transactionID uuid.UUID, in TransactionInput) error {
	err := tx.QueryRow(ctx,
		`UPDATE transactions SET kind = $3::transaction_kind, amount_minor = $4, occurred_on = $5,
			account_id = $6, to_account_id = $7, category_id = $8, project_id = $9, payee = $10,
			note = $11
		WHERE id = $1 AND workspace_id = $2 AND deleted_at IS NULL
		RETURNING id`,
		transactionID, workspaceID, in.Kind, in.AmountMinor, in.OccurredOn, in.AccountID,
		in.ToAccountID, in.CategoryID, in.ProjectID, in.Payee, in.Note,
	).Scan(&transactionID)
	if dbx.IsNoRows(err) {
		return notFound("The transaction does not exist.")
	}

	if err != nil {
		return fmt.Errorf("update the transaction: %w", err)
	}

	return setTags(ctx, tx, transactionTags, transactionID, in.TagIDs)
}

// DeleteTransaction removes a transaction, its tag links and its receipt, file included.
func (s *Service) DeleteTransaction(ctx context.Context, workspaceID, transactionID uuid.UUID) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin the transaction delete: %w", err)
	}

	// Rolling back after a commit is a no-op, so this only cleans up when an error returns early.
	defer func() { _ = tx.Rollback(ctx) }()

	receiptKeys, err := deleteTransactions(ctx, tx, workspaceID, []uuid.UUID{transactionID})
	if err != nil {
		return err
	}

	err = tx.Commit(ctx)
	if err != nil {
		return fmt.Errorf("commit the transaction delete: %w", err)
	}

	s.removeReceiptFiles(ctx, receiptKeys)

	return nil
}

// deleteTransactions removes the transactions with their tag links and receipt rows inside the
// database transaction, and returns the keys of the receipt files. The caller removes those files
// only after the database transaction commits. It returns a not-found error unless every ID is a
// transaction of the workspace. DeleteTransaction and the bulk delete share it.
func deleteTransactions(ctx context.Context, tx pgx.Tx, workspaceID uuid.UUID, transactionIDs []uuid.UUID) ([]uuid.UUID, error) {
	ids := dbx.UUIDStrings(transactionIDs)

	result, err := tx.Exec(ctx,
		`UPDATE transactions SET deleted_at = now()
		WHERE id = ANY($1::uuid[]) AND workspace_id = $2 AND deleted_at IS NULL`,
		ids, workspaceID,
	)
	if err != nil {
		return nil, fmt.Errorf("delete the transaction: %w", err)
	}

	if result.RowsAffected() != int64(len(transactionIDs)) {
		return nil, notFound("The transaction does not exist.")
	}

	_, err = tx.Exec(ctx,
		`UPDATE transaction_tags SET deleted_at = now()
		WHERE transaction_id = ANY($1::uuid[]) AND deleted_at IS NULL`,
		ids,
	)
	if err != nil {
		return nil, fmt.Errorf("delete the tag links of the transaction: %w", err)
	}

	rows, err := tx.Query(ctx,
		`UPDATE receipts SET deleted_at = now()
		WHERE transaction_id = ANY($1::uuid[]) AND deleted_at IS NULL RETURNING id`,
		ids,
	)
	if err != nil {
		return nil, fmt.Errorf("delete the receipt of the transaction: %w", err)
	}

	receiptKeys, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return nil, fmt.Errorf("read the deleted receipt: %w", err)
	}

	return receiptKeys, nil
}
