package receipts

import (
	"fmt"
	"io"
	"net/http"
)

// File is a receipt that was read and checked, ready to save.
type File struct {
	// Content is the bytes of the file.
	Content []byte

	// ContentType is application/pdf, image/jpeg or image/png, found from the bytes and not from
	// anything the client claimed.
	ContentType string
}

// allowedTypes are the content types a receipt can have.
var allowedTypes = map[string]bool{
	"application/pdf": true,
	"image/jpeg":      true,
	"image/png":       true,
}

// Read reads a receipt from a reader and checks it. It reads at most MaxSizeBytes plus one byte,
// so a huge upload is turned away without being held in memory. The type comes from sniffing the
// bytes, because a client can send any content-type header for any file.
func Read(source io.Reader) (File, error) {
	content, err := io.ReadAll(io.LimitReader(source, MaxSizeBytes+1))
	if err != nil {
		return File{}, fmt.Errorf("read the receipt: %w", err)
	}

	if len(content) == 0 {
		return File{}, ErrEmpty
	}

	if len(content) > MaxSizeBytes {
		return File{}, ErrTooLarge
	}

	contentType := http.DetectContentType(content)
	if !allowedTypes[contentType] {
		return File{}, ErrUnsupportedType
	}

	return File{Content: content, ContentType: contentType}, nil
}
