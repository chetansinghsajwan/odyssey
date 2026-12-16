// Package receipts keeps the receipt files of transactions. The Store interface hides where the
// bytes live, so the local disk store used now can be replaced by object storage later. The
// package knows nothing about transactions: it stores a file under a key and reads it back.
package receipts

import (
	"context"
	"errors"
	"io"
	"time"

	"github.com/google/uuid"
)

// MaxSizeBytes is the largest receipt file accepted, 10 MB.
const MaxSizeBytes = 10 * 1024 * 1024

// The reasons a file is not accepted as a receipt or cannot be read back.
var (
	// ErrTooLarge means the file is bigger than MaxSizeBytes.
	ErrTooLarge = errors.New("the receipt is larger than 10 MB")

	// ErrUnsupportedType means the bytes are not a PDF, a JPEG or a PNG.
	ErrUnsupportedType = errors.New("the receipt must be a PDF, JPEG or PNG file")

	// ErrEmpty means the file has no bytes.
	ErrEmpty = errors.New("the receipt file is empty")

	// ErrNotFound means the store has no file under the key.
	ErrNotFound = errors.New("the receipt file does not exist")
)

// Stored is a file in a Store.
type Stored struct {
	// Key is the key the file is stored under.
	Key uuid.UUID

	// ModTime is when the file was last written.
	ModTime time.Time
}

// Store saves, reads and removes receipt files by key. The key is an ID the caller generates, never
// a name the user chose, so no key can point outside the store.
type Store interface {
	// Save writes the content under the key, replacing any file already there. A failed save
	// leaves no partial file behind.
	Save(ctx context.Context, key uuid.UUID, content []byte) error

	// Open returns the file under the key, which the caller closes. It returns ErrNotFound when
	// the store has none.
	Open(ctx context.Context, key uuid.UUID) (io.ReadCloser, error)

	// Delete removes the file under the key. Removing a file that is already gone is not an
	// error, so a delete can be repeated.
	Delete(ctx context.Context, key uuid.UUID) error

	// List returns every file in the store, so a sweep can find the ones no row points at.
	List(ctx context.Context) ([]Stored, error)
}
