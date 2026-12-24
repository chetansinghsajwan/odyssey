package receipts_test

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/odyssey/backend/internal/receipts"
)

// fakeS3 is an in-memory S3 server for one bucket. It answers the calls S3Store makes and does not
// check signatures.
type fakeS3 struct {
	mu      sync.Mutex
	objects map[string][]byte
}

// ServeHTTP handles a path-style request: /bucket/key, or /bucket for a listing.
func (f *fakeS3) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()

	path := strings.TrimPrefix(r.URL.Path, "/")
	_, key, _ := strings.Cut(path, "/")

	switch {
	case r.Method == http.MethodGet && key == "":
		type object struct {
			Key          string
			LastModified time.Time
			Size         int
		}

		result := struct {
			XMLName  xml.Name `xml:"ListBucketResult"`
			Contents []object
		}{}

		for name, content := range f.objects {
			result.Contents = append(result.Contents, object{name, time.Now(), len(content)})
		}

		w.Header().Set("Content-Type", "application/xml")
		_ = xml.NewEncoder(w).Encode(result)
	case r.Method == http.MethodPut:
		content, _ := io.ReadAll(r.Body)
		if strings.HasPrefix(r.Header.Get("X-Amz-Content-Sha256"), "STREAMING-") {
			content = decodeChunks(content)
		}

		f.objects[key] = content
	case r.Method == http.MethodGet || r.Method == http.MethodHead:
		content, found := f.objects[key]
		if !found {
			w.Header().Set("Content-Type", "application/xml")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`<?xml version="1.0"?><Error><Code>NoSuchKey</Code><Message>missing</Message></Error>`))

			return
		}

		w.Header().Set("Content-Length", http.StatusText(0))
		http.ServeContent(w, r, key, time.Now(), bytes.NewReader(content))
	case r.Method == http.MethodDelete:
		delete(f.objects, key)
		w.WriteHeader(http.StatusNoContent)
	}
}

// decodeChunks reads the aws-chunked body that S3 clients send over plain HTTP: chunks of
// `<hex size>;chunk-signature=...\r\n<data>\r\n`, ended by a chunk of size 0.
func decodeChunks(body []byte) []byte {
	var content []byte

	for {
		header, rest, found := bytes.Cut(body, []byte("\r\n"))
		if !found {
			return content
		}

		size, err := strconv.ParseInt(strings.SplitN(string(header), ";", 2)[0], 16, 64)
		if err != nil || size == 0 || int64(len(rest)) < size {
			return content
		}

		content = append(content, rest[:size]...)
		body = rest[size+2:]
	}
}

// newS3Store returns a store on a fake S3 server.
func newS3Store(t *testing.T) *receipts.S3Store {
	t.Helper()

	server := httptest.NewServer(&fakeS3{objects: map[string][]byte{}})
	t.Cleanup(server.Close)

	store, err := receipts.NewS3Store(receipts.S3Settings{
		Endpoint: server.URL, Region: "us-east-2", Bucket: "receipts", AccessKeyID: "id", SecretAccessKey: "secret",
	})
	if err != nil {
		t.Fatalf("NewS3Store: %v", err)
	}

	return store
}

func TestS3StoreRoundTrip(t *testing.T) {
	store := newS3Store(t)
	ctx := context.Background()
	key := uuid.New()

	err := store.Save(ctx, key, pdfBytes)
	if err != nil {
		t.Fatalf("Save: %v", err)
	}

	file, err := store.Open(ctx, key)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	got, err := io.ReadAll(file)
	_ = file.Close()

	if err != nil || !bytes.Equal(got, pdfBytes) {
		t.Fatalf("Open read %q, %v, want the saved bytes", got, err)
	}

	list, err := store.List(ctx)
	if err != nil || len(list) != 1 || list[0].Key != key {
		t.Fatalf("List = %v, %v, want the one key", list, err)
	}

	err = store.Delete(ctx, key)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}

	_, err = store.Open(ctx, key)
	if !errors.Is(err, receipts.ErrNotFound) {
		t.Errorf("Open after Delete error = %v, want ErrNotFound", err)
	}

	err = store.Delete(ctx, key)
	if err != nil {
		t.Errorf("a second Delete: %v", err)
	}
}

func TestNewS3StoreRejectsABadEndpoint(t *testing.T) {
	_, err := receipts.NewS3Store(receipts.S3Settings{Endpoint: "not a url", Bucket: "b"})
	if err == nil {
		t.Error("NewS3Store accepted an endpoint with no host")
	}
}
