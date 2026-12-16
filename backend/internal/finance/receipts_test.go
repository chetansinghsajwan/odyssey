package finance_test

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/odyssey/backend/internal/finance"
	"github.com/chetansinghsajwan/odyssey/backend/internal/receipts"
)

// The smallest files the type sniffer recognises.
var (
	pdfFile = []byte("%PDF-1.4\n1 0 obj\n<<>>\nendobj\n")
	pngFile = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x06\x00\x00\x00")
)

// storedFiles returns the names of the files in the receipt directory.
func (f fixture) storedFiles(t *testing.T) []string {
	t.Helper()

	entries, err := os.ReadDir(f.receiptDir)
	if err != nil {
		t.Fatal(err)
	}

	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name()
	}

	return names
}

// TestReceiptUploadReplaceDownloadDelete walks one receipt through its life.
func TestReceiptUploadReplaceDownloadDelete(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	transaction := f.mustCreate(t, f.expense(100, date(2026, time.December, 1)))

	withReceipt, err := f.service.PutReceipt(ctx, f.workspaceID, transaction.ID, "  bill.pdf ", bytes.NewReader(pdfFile))
	if err != nil {
		t.Fatalf("PutReceipt: %v", err)
	}

	want := finance.Receipt{FileName: "bill.pdf", ContentType: "application/pdf", SizeBytes: int64(len(pdfFile))}
	if withReceipt.Receipt == nil || *withReceipt.Receipt != want {
		t.Fatalf("receipt = %+v, want %+v", withReceipt.Receipt, want)
	}

	if len(f.storedFiles(t)) != 1 {
		t.Fatalf("files = %v, want one", f.storedFiles(t))
	}

	// Replacing keeps one file and one receipt, and the new type is the sniffed one.
	replaced, err := f.service.PutReceipt(ctx, f.workspaceID, transaction.ID, "photo.png", bytes.NewReader(pngFile))
	if err != nil || replaced.Receipt == nil || replaced.Receipt.ContentType != "image/png" {
		t.Fatalf("replace = %+v, %v", replaced.Receipt, err)
	}

	if len(f.storedFiles(t)) != 1 {
		t.Errorf("files after replace = %v, want one", f.storedFiles(t))
	}

	file, err := f.service.GetReceipt(ctx, f.workspaceID, transaction.ID)
	if err != nil {
		t.Fatalf("GetReceipt: %v", err)
	}

	content, err := io.ReadAll(file.Content)
	_ = file.Content.Close()

	if err != nil || !bytes.Equal(content, pngFile) || file.ContentType != "image/png" || file.FileName != "photo.png" {
		t.Errorf("downloaded %q (%s, %s), %v", content, file.ContentType, file.FileName, err)
	}

	err = f.service.DeleteReceipt(ctx, f.workspaceID, transaction.ID)
	if err != nil {
		t.Fatalf("DeleteReceipt: %v", err)
	}

	if len(f.storedFiles(t)) != 0 {
		t.Errorf("files after delete = %v, want none", f.storedFiles(t))
	}

	_, err = f.service.GetReceipt(ctx, f.workspaceID, transaction.ID)
	wantKind(t, "download after delete", err, finance.KindNotFound)

	err = f.service.DeleteReceipt(ctx, f.workspaceID, transaction.ID)
	wantKind(t, "delete twice", err, finance.KindNotFound)

	got, err := f.service.GetTransaction(ctx, f.workspaceID, transaction.ID)
	if err != nil || got.Receipt != nil {
		t.Errorf("transaction receipt = %+v, %v, want none", got.Receipt, err)
	}
}

// TestReceiptRejected checks the files and names that are turned away, and that a rejected upload
// keeps the old receipt and leaves no stray file.
func TestReceiptRejected(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	transaction := f.mustCreate(t, f.expense(100, date(2026, time.December, 1)))

	_, err := f.service.PutReceipt(ctx, f.workspaceID, transaction.ID, "keep.pdf", bytes.NewReader(pdfFile))
	if err != nil {
		t.Fatal(err)
	}

	tooLarge := append([]byte("%PDF-"), make([]byte, receipts.MaxSizeBytes)...)

	cases := []struct {
		name     string
		fileName string
		content  []byte
	}{
		{"text file", "notes.pdf", []byte("just some text pretending to be a pdf")},
		{"html file", "page.png", []byte("<html><script>alert(1)</script></html>")},
		{"too large", "big.pdf", tooLarge},
		{"empty", "empty.pdf", nil},
		{"no name", "  ", pdfFile},
		{"long name", strings.Repeat("a", 256), pdfFile},
	}

	for _, c := range cases {
		_, err = f.service.PutReceipt(ctx, f.workspaceID, transaction.ID, c.fileName, bytes.NewReader(c.content))
		wantKind(t, c.name, err, finance.KindInvalid)
	}

	got, err := f.service.GetTransaction(ctx, f.workspaceID, transaction.ID)
	if err != nil || got.Receipt == nil || got.Receipt.FileName != "keep.pdf" {
		t.Errorf("receipt after rejections = %+v, %v, want keep.pdf", got.Receipt, err)
	}

	if len(f.storedFiles(t)) != 1 {
		t.Errorf("files = %v, want only the kept one", f.storedFiles(t))
	}

	_, err = f.service.PutReceipt(ctx, f.workspaceID, uuid.New(), "x.pdf", bytes.NewReader(pdfFile))
	wantKind(t, "unknown transaction", err, finance.KindNotFound)
}

// TestReceiptFileNameNeverReachesTheDisk checks a path-traversal name is stored as text and the
// file lands in the receipt directory under a generated name.
func TestReceiptFileNameNeverReachesTheDisk(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	transaction := f.mustCreate(t, f.expense(100, date(2026, time.December, 1)))

	evil := "../../../../etc/passwd"

	withReceipt, err := f.service.PutReceipt(ctx, f.workspaceID, transaction.ID, evil, bytes.NewReader(pdfFile))
	if err != nil {
		t.Fatalf("PutReceipt: %v", err)
	}

	if withReceipt.Receipt == nil || withReceipt.Receipt.FileName != evil {
		t.Errorf("stored name = %+v, want the text kept as given", withReceipt.Receipt)
	}

	files := f.storedFiles(t)
	if len(files) != 1 {
		t.Fatalf("files = %v, want one", files)
	}

	_, err = uuid.Parse(files[0])
	if err != nil {
		t.Errorf("file name %q is not a generated ID: %v", files[0], err)
	}

	// Nothing was written above the receipt directory.
	parent, err := os.ReadDir(filepath.Dir(f.receiptDir))
	if err != nil {
		t.Fatal(err)
	}

	for _, entry := range parent {
		if entry.Name() == "passwd" || entry.Name() == "etc" {
			t.Errorf("found %s next to the receipt directory", entry.Name())
		}
	}
}

// TestTransactionDeleteRemovesTheReceiptFile checks that deleting a transaction removes its file.
func TestTransactionDeleteRemovesTheReceiptFile(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	transaction := f.mustCreate(t, f.expense(100, date(2026, time.December, 1)))

	_, err := f.service.PutReceipt(ctx, f.workspaceID, transaction.ID, "bill.pdf", bytes.NewReader(pdfFile))
	if err != nil {
		t.Fatal(err)
	}

	err = f.service.DeleteTransaction(ctx, f.workspaceID, transaction.ID)
	if err != nil {
		t.Fatal(err)
	}

	if len(f.storedFiles(t)) != 0 {
		t.Errorf("files = %v, want none after the transaction went", f.storedFiles(t))
	}
}

// TestConcurrentReceiptUploads checks that uploads to one transaction at the same time all
// succeed one after the other, leaving one live row and one file, and no server error.
func TestConcurrentReceiptUploads(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	transaction := f.mustCreate(t, f.expense(100, date(2026, time.December, 1)))

	const uploads = 8

	errs := make(chan error, uploads)

	for range uploads {
		go func() {
			_, err := f.service.PutReceipt(ctx, f.workspaceID, transaction.ID, "bill.pdf", bytes.NewReader(pdfFile))
			errs <- err
		}()
	}

	for range uploads {
		err := <-errs
		if err != nil {
			t.Errorf("PutReceipt: %v", err)
		}
	}

	if len(f.storedFiles(t)) != 1 {
		t.Errorf("files = %v, want one", f.storedFiles(t))
	}

	live, err := f.service.LiveReceiptKeys(ctx)
	if err != nil {
		t.Fatalf("LiveReceiptKeys: %v", err)
	}

	if !live[uuid.MustParse(f.storedFiles(t)[0])] {
		t.Error("the stored file has no live receipt row")
	}
}
