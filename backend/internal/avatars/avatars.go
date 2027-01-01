// Package avatars keeps users' profile pictures. The picture's bytes live in the receipt store
// under a key the server generates, and the users table points at them.
package avatars

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/chetansinghsajwan/odyssey/backend/internal/receipts"
)

// MaxSizeBytes is the largest picture accepted, 2 MB. A profile picture shows small, so a bigger
// file only costs storage and load time.
const MaxSizeBytes = 2 * 1024 * 1024

// Kind is the sort of failure an Error reports.
type Kind int

// The kinds of Error.
const (
	// KindNotFound means the user has no picture.
	KindNotFound Kind = iota + 1

	// KindInvalid means the upload is not an acceptable picture.
	KindInvalid
)

// Error is a failure the user caused, with a message written for them.
type Error struct {
	// Kind says what sort of failure it is.
	Kind Kind

	// Message is shown to the user.
	Message string
}

// Error returns the message.
func (e *Error) Error() string {
	return e.Message
}

// Picture is a stored picture with its bytes, which the caller closes.
type Picture struct {
	// Content is the file's bytes.
	Content io.ReadCloser

	// ContentType is image/jpeg or image/png.
	ContentType string

	// SizeBytes is the length of Content.
	SizeBytes int64
}

// Service saves, reads and removes profile pictures.
type Service struct {
	// pool is the database connection pool.
	pool *pgxpool.Pool

	// store holds the files.
	store receipts.Store
}

// New returns a Service that keeps the rows in the pool and the files in the store.
func New(pool *pgxpool.Pool, store receipts.Store) *Service {
	return &Service{pool: pool, store: store}
}

// Put sets the user's picture, replacing the one they have. The bytes are read from the source,
// checked for size and sniffed for their real type, then saved under a new key.
func (s *Service) Put(ctx context.Context, userID uuid.UUID, source io.Reader) error {
	file, err := receipts.Read(io.LimitReader(source, MaxSizeBytes+1))
	if errors.Is(err, receipts.ErrEmpty) {
		return &Error{Kind: KindInvalid, Message: "The picture file is empty."}
	}

	if err != nil && !errors.Is(err, receipts.ErrUnsupportedType) {
		return err
	}

	if len(file.Content) > MaxSizeBytes {
		return &Error{Kind: KindInvalid, Message: "The picture is larger than 2 MB."}
	}

	if errors.Is(err, receipts.ErrUnsupportedType) || (file.ContentType != "image/jpeg" && file.ContentType != "image/png") {
		return &Error{Kind: KindInvalid, Message: "The picture must be a JPEG or PNG file."}
	}

	key, err := uuid.NewV7()
	if err != nil {
		return fmt.Errorf("make a picture key: %w", err)
	}

	err = s.store.Save(ctx, key, file.Content)
	if err != nil {
		return err
	}

	old, err := s.swap(ctx, userID, &key, &file.ContentType, len(file.Content))
	if err != nil {
		// The new file has no row, so nothing would ever remove it.
		s.remove(ctx, &key)

		return err
	}

	s.remove(ctx, old)

	return nil
}

// Get returns the user's picture with its bytes.
func (s *Service) Get(ctx context.Context, userID uuid.UUID) (Picture, error) {
	var (
		key     *uuid.UUID
		picture Picture
		kind    *string
		size    *int64
	)

	err := s.pool.QueryRow(ctx,
		`SELECT avatar_key, avatar_content_type, avatar_size_bytes FROM users WHERE id = $1 AND deleted_at IS NULL`,
		userID,
	).Scan(&key, &kind, &size)
	if err != nil {
		return Picture{}, fmt.Errorf("get the picture: %w", err)
	}

	if key == nil || kind == nil || size == nil {
		return Picture{}, &Error{Kind: KindNotFound, Message: "You have no profile picture."}
	}

	content, err := s.store.Open(ctx, *key)
	if err != nil {
		return Picture{}, fmt.Errorf("open the picture %s: %w", *key, err)
	}

	picture.Content = content
	picture.ContentType = *kind
	picture.SizeBytes = *size

	return picture, nil
}

// Delete removes the user's picture, file included. Removing a picture that is already gone is
// not an error.
func (s *Service) Delete(ctx context.Context, userID uuid.UUID) error {
	old, err := s.swap(ctx, userID, nil, nil, 0)
	if err != nil {
		return err
	}

	s.remove(ctx, old)

	return nil
}

// LiveKeys returns the keys of the pictures users have, so the sweep of the shared store keeps
// them.
func (s *Service) LiveKeys(ctx context.Context) (map[uuid.UUID]bool, error) {
	rows, err := s.pool.Query(ctx, `SELECT avatar_key FROM users WHERE avatar_key IS NOT NULL`)
	if err != nil {
		return nil, fmt.Errorf("list the pictures: %w", err)
	}

	keys, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return nil, fmt.Errorf("read the pictures: %w", err)
	}

	live := make(map[uuid.UUID]bool, len(keys))
	for _, key := range keys {
		live[key] = true
	}

	return live, nil
}

// swap points the user's row at a new picture, or at none when key is nil, and returns the key of
// the picture it replaced. It locks the row first, so two uploads at once run one after the other
// and each old file is returned once.
func (s *Service) swap(ctx context.Context, userID uuid.UUID, key *uuid.UUID, contentType *string, size int) (*uuid.UUID, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin the picture change: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var old *uuid.UUID

	err = tx.QueryRow(ctx, `SELECT avatar_key FROM users WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`, userID).Scan(&old)
	if err != nil {
		return nil, fmt.Errorf("lock the user for the picture change: %w", err)
	}

	var sizeBytes *int
	if key != nil {
		sizeBytes = &size
	}

	_, err = tx.Exec(ctx,
		`UPDATE users SET avatar_key = $2, avatar_content_type = $3, avatar_size_bytes = $4, updated_at = now() WHERE id = $1`,
		userID, key, contentType, sizeBytes,
	)
	if err != nil {
		return nil, fmt.Errorf("change the picture: %w", err)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return nil, fmt.Errorf("commit the picture change: %w", err)
	}

	return old, nil
}

// remove deletes a picture file that no row points at any more. A failure is logged and not
// returned: the user's change has happened, and the sweep deletes a file left behind.
func (s *Service) remove(ctx context.Context, key *uuid.UUID) {
	if key == nil {
		return
	}

	err := s.store.Delete(ctx, *key)
	if err != nil {
		slog.Error("remove a picture file", "key", *key, "error", err)
	}
}
