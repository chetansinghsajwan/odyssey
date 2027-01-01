package avatars_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/odyssey/backend/internal/accounts"
	"github.com/chetansinghsajwan/odyssey/backend/internal/avatars"
	"github.com/chetansinghsajwan/odyssey/backend/internal/receipts"
	"github.com/chetansinghsajwan/odyssey/backend/internal/testdb"
)

// png is the start of a PNG file, enough for the type sniffing to call it image/png.
var png = append([]byte("\x89PNG\r\n\x1a\n"), bytes.Repeat([]byte{0}, 64)...)

// newService returns the service on the test database, a store in a temporary directory and a
// fresh user.
func newService(t *testing.T) (*avatars.Service, receipts.Store, uuid.UUID) {
	t.Helper()

	pool := testdb.Open(t)

	store, err := receipts.NewDiskStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewDiskStore: %v", err)
	}

	user, err := accounts.New(pool).SignUp(context.Background(), uuid.NewString()+"@example.com", "a long enough password", "Ada", "Asia/Kolkata")
	if err != nil {
		t.Fatalf("SignUp: %v", err)
	}

	return avatars.New(pool, store), store, user.ID
}

// assertKind fails the test unless err is an avatars error of the kind.
func assertKind(t *testing.T, what string, err error, kind avatars.Kind) {
	t.Helper()

	var avatarError *avatars.Error
	if !errors.As(err, &avatarError) || avatarError.Kind != kind {
		t.Errorf("%s error = %v, want kind %d", what, err, kind)
	}
}

func TestPutGetReplaceDelete(t *testing.T) {
	ctx := context.Background()
	service, store, userID := newService(t)

	_, err := service.Get(ctx, userID)
	assertKind(t, "Get before Put", err, avatars.KindNotFound)

	err = service.Put(ctx, userID, bytes.NewReader(png))
	if err != nil {
		t.Fatalf("Put: %v", err)
	}

	picture, err := service.Get(ctx, userID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}

	content, _ := io.ReadAll(picture.Content)
	_ = picture.Content.Close()

	if picture.ContentType != "image/png" || picture.SizeBytes != int64(len(png)) || !bytes.Equal(content, png) {
		t.Errorf("Get = %q, %d bytes, want the PNG back", picture.ContentType, picture.SizeBytes)
	}

	// A second upload replaces the first, and the first file goes.
	err = service.Put(ctx, userID, bytes.NewReader(png))
	if err != nil {
		t.Fatalf("second Put: %v", err)
	}

	assertFiles(t, store, 1)

	live, err := service.LiveKeys(ctx)
	if err != nil || len(live) == 0 {
		t.Errorf("LiveKeys = %v, %v, want the picture's key", live, err)
	}

	err = service.Delete(ctx, userID)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}

	assertFiles(t, store, 0)

	_, err = service.Get(ctx, userID)
	assertKind(t, "Get after Delete", err, avatars.KindNotFound)

	err = service.Delete(ctx, userID)
	if err != nil {
		t.Errorf("second Delete: %v, want no error", err)
	}
}

func TestPutRejectsWhatIsNotAPicture(t *testing.T) {
	ctx := context.Background()
	service, store, userID := newService(t)

	cases := map[string][]byte{
		"empty":     {},
		"pdf":       []byte("%PDF-1.7\n" + string(bytes.Repeat([]byte{' '}, 64))),
		"too large": append(append([]byte{}, png...), make([]byte, avatars.MaxSizeBytes)...),
	}

	for name, content := range cases {
		err := service.Put(ctx, userID, bytes.NewReader(content))
		assertKind(t, name, err, avatars.KindInvalid)
	}

	assertFiles(t, store, 0)
}

// assertFiles fails the test unless the store holds that many files.
func assertFiles(t *testing.T, store receipts.Store, want int) {
	t.Helper()

	stored, err := store.List(context.Background())
	if err != nil || len(stored) != want {
		t.Errorf("store holds %d files (%v), want %d", len(stored), err, want)
	}
}
