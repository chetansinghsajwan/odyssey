package receipts_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/odyssey/backend/internal/receipts"
)

// pdfBytes, pngBytes and jpegBytes are the smallest headers the type sniffer recognises.
var (
	pdfBytes  = []byte("%PDF-1.4\n1 0 obj\n<<>>\nendobj\n")
	pngBytes  = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x06\x00\x00\x00")
	jpegBytes = []byte("\xff\xd8\xff\xe0\x00\x10JFIF\x00\x01\x01\x00\x00\x01\x00\x01\x00\x00")
)

// TestReadSniffsTheType checks that the type comes from the bytes.
func TestReadSniffsTheType(t *testing.T) {
	cases := []struct {
		name    string
		content []byte
		want    string
	}{
		{"pdf", pdfBytes, "application/pdf"},
		{"png", pngBytes, "image/png"},
		{"jpeg", jpegBytes, "image/jpeg"},
	}

	for _, c := range cases {
		file, err := receipts.Read(bytes.NewReader(c.content))
		if err != nil || file.ContentType != c.want {
			t.Errorf("%s: Read = %q, %v, want %q", c.name, file.ContentType, err, c.want)
		}
	}
}

// TestReadRejects checks the files that are not receipts.
func TestReadRejects(t *testing.T) {
	cases := []struct {
		name    string
		content []byte
		want    error
	}{
		{"text", []byte("hello, this is not a receipt"), receipts.ErrUnsupportedType},
		{"html", []byte("<html><body>hi</body></html>"), receipts.ErrUnsupportedType},
		{"gif", []byte("GIF89a\x01\x00\x01\x00"), receipts.ErrUnsupportedType},
		{"empty", nil, receipts.ErrEmpty},
		{"too large", append([]byte("%PDF-"), make([]byte, receipts.MaxSizeBytes)...), receipts.ErrTooLarge},
	}

	for _, c := range cases {
		_, err := receipts.Read(bytes.NewReader(c.content))
		if !errors.Is(err, c.want) {
			t.Errorf("%s: err = %v, want %v", c.name, err, c.want)
		}
	}
}

// TestReadAcceptsTheLimit checks that a file of exactly the largest size is accepted.
func TestReadAcceptsTheLimit(t *testing.T) {
	content := append([]byte("%PDF-"), make([]byte, receipts.MaxSizeBytes-5)...)

	file, err := receipts.Read(bytes.NewReader(content))
	if err != nil || len(file.Content) != receipts.MaxSizeBytes {
		t.Fatalf("Read = %d bytes, %v, want the whole file", len(file.Content), err)
	}
}

// TestDiskStoreRoundTrip checks save, open, replace and delete, and that deleting twice is fine.
func TestDiskStoreRoundTrip(t *testing.T) {
	ctx := context.Background()

	store, err := receipts.NewDiskStore(filepath.Join(t.TempDir(), "nested", "receipts"))
	if err != nil {
		t.Fatalf("NewDiskStore: %v", err)
	}

	key := uuid.New()

	_, err = store.Open(ctx, key)
	if !errors.Is(err, receipts.ErrNotFound) {
		t.Fatalf("Open before Save: err = %v, want ErrNotFound", err)
	}

	for _, content := range [][]byte{pdfBytes, pngBytes} {
		err = store.Save(ctx, key, content)
		if err != nil {
			t.Fatalf("Save: %v", err)
		}

		reader, err := store.Open(ctx, key)
		if err != nil {
			t.Fatalf("Open: %v", err)
		}

		got, err := io.ReadAll(reader)
		_ = reader.Close()

		if err != nil || !bytes.Equal(got, content) {
			t.Fatalf("Open read %q, %v, want %q", got, err, content)
		}
	}

	err = store.Delete(ctx, key)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}

	err = store.Delete(ctx, key)
	if err != nil {
		t.Fatalf("Delete again: %v", err)
	}

	_, err = store.Open(ctx, key)
	if !errors.Is(err, receipts.ErrNotFound) {
		t.Fatalf("Open after Delete: err = %v, want ErrNotFound", err)
	}
}

// TestDiskStoreLeavesNoTemporaryFiles checks that a save leaves only the receipt file in the
// directory, named by its key.
func TestDiskStoreLeavesNoTemporaryFiles(t *testing.T) {
	dir := t.TempDir()

	store, err := receipts.NewDiskStore(dir)
	if err != nil {
		t.Fatal(err)
	}

	key := uuid.New()

	err = store.Save(context.Background(), key, pdfBytes)
	if err != nil {
		t.Fatal(err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 1 || entries[0].Name() != key.String() {
		names := make([]string, len(entries))
		for i, entry := range entries {
			names[i] = entry.Name()
		}

		t.Fatalf("directory holds %s, want only %s", strings.Join(names, ", "), key)
	}
}

// TestSweepDeletesOldOrphans checks that a sweep removes only the files that are old and have no
// live row.
func TestSweepDeletesOldOrphans(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()

	store, err := receipts.NewDiskStore(dir)
	if err != nil {
		t.Fatal(err)
	}

	liveKey, oldOrphan, youngOrphan := uuid.New(), uuid.New(), uuid.New()

	for _, key := range []uuid.UUID{liveKey, oldOrphan, youngOrphan} {
		err = store.Save(ctx, key, pdfBytes)
		if err != nil {
			t.Fatal(err)
		}
	}

	// A file that is not a key is left alone.
	err = os.WriteFile(filepath.Join(dir, ".upload-keep"), pdfBytes, 0o600)
	if err != nil {
		t.Fatal(err)
	}

	week := time.Now().Add(-7 * 24 * time.Hour)

	for _, key := range []uuid.UUID{liveKey, oldOrphan} {
		err = os.Chtimes(filepath.Join(dir, key.String()), week, week)
		if err != nil {
			t.Fatal(err)
		}
	}

	live := func(context.Context) (map[uuid.UUID]bool, error) {
		return map[uuid.UUID]bool{liveKey: true}, nil
	}

	count, err := receipts.Sweep(ctx, store, live, receipts.OrphanAge)
	if err != nil || count != 1 {
		t.Fatalf("Sweep = %d, %v, want 1", count, err)
	}

	for key, wantFound := range map[uuid.UUID]bool{liveKey: true, oldOrphan: false, youngOrphan: true} {
		_, err = os.Stat(filepath.Join(dir, key.String()))
		if (err == nil) != wantFound {
			t.Errorf("file %s present = %v, want %v", key, err == nil, wantFound)
		}
	}
}
