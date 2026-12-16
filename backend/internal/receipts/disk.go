package receipts

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

// Directory and file permissions: only the server's own user reads receipts.
const (
	dirMode  fs.FileMode = 0o750
	fileMode fs.FileMode = 0o600
)

// DiskStore keeps receipts as files in one directory on the local disk, each named by its key.
type DiskStore struct {
	// dir is the directory that holds the files.
	dir string
}

// NewDiskStore returns a store that keeps its files in dir, creating the directory when it is
// missing.
func NewDiskStore(dir string) (*DiskStore, error) {
	err := os.MkdirAll(dir, dirMode)
	if err != nil {
		return nil, fmt.Errorf("create the receipts directory %q: %w", dir, err)
	}

	return &DiskStore{dir: dir}, nil
}

// path returns where the file of a key lives. A UUID's text has only hex digits and dashes, so
// the result always stays inside the directory.
func (s *DiskStore) path(key uuid.UUID) string {
	return filepath.Join(s.dir, key.String())
}

// Save writes the content to a temporary file, flushes it to the disk and renames it into place,
// so a reader never sees a half-written receipt and a power cut does not leave an empty one.
func (s *DiskStore) Save(_ context.Context, key uuid.UUID, content []byte) error {
	temp, err := os.CreateTemp(s.dir, ".upload-*")
	if err != nil {
		return fmt.Errorf("create the receipt file: %w", err)
	}

	// The temporary file is gone after the rename, so this only cleans up when an error returns
	// early. Its own error does not matter then.
	defer func() { _ = os.Remove(temp.Name()) }()

	_, err = temp.Write(content)
	if err != nil {
		_ = temp.Close()

		return fmt.Errorf("write the receipt file: %w", err)
	}

	err = temp.Chmod(fileMode)
	if err != nil {
		_ = temp.Close()

		return fmt.Errorf("set the receipt file mode: %w", err)
	}

	err = temp.Sync()
	if err != nil {
		_ = temp.Close()

		return fmt.Errorf("flush the receipt file: %w", err)
	}

	err = temp.Close()
	if err != nil {
		return fmt.Errorf("close the receipt file: %w", err)
	}

	err = os.Rename(temp.Name(), s.path(key))
	if err != nil {
		return fmt.Errorf("move the receipt file into place: %w", err)
	}

	return s.syncDir()
}

// syncDir flushes the directory, so the rename survives a power cut.
func (s *DiskStore) syncDir() error {
	dir, err := os.Open(s.dir)
	if err != nil {
		return fmt.Errorf("open the receipts directory: %w", err)
	}

	err = dir.Sync()
	_ = dir.Close()

	if err != nil {
		return fmt.Errorf("flush the receipts directory: %w", err)
	}

	return nil
}

// List returns the stored files. A name that is not a key, such as a temporary upload file, is
// left out.
func (s *DiskStore) List(_ context.Context) ([]Stored, error) {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil, fmt.Errorf("list the receipts directory: %w", err)
	}

	stored := make([]Stored, 0, len(entries))

	for _, entry := range entries {
		key, err := uuid.Parse(entry.Name())
		if err != nil || entry.IsDir() {
			continue
		}

		info, err := entry.Info()
		if errors.Is(err, fs.ErrNotExist) {
			// Deleted since the listing began.
			continue
		}

		if err != nil {
			return nil, fmt.Errorf("read the receipt file %s: %w", key, err)
		}

		stored = append(stored, Stored{Key: key, ModTime: info.ModTime()})
	}

	return stored, nil
}

// Open returns the file of a key.
func (s *DiskStore) Open(_ context.Context, key uuid.UUID) (io.ReadCloser, error) {
	file, err := os.Open(s.path(key))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("open the receipt file: %w", err)
	}

	return file, nil
}

// Delete removes the file of a key. A file that is already gone is fine.
func (s *DiskStore) Delete(_ context.Context, key uuid.UUID) error {
	err := os.Remove(s.path(key))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("delete the receipt file: %w", err)
	}

	return nil
}
