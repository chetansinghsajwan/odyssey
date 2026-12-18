package notes_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/odyssey/backend/internal/accounts"
	"github.com/chetansinghsajwan/odyssey/backend/internal/notes"
	"github.com/chetansinghsajwan/odyssey/backend/internal/testdb"
	"github.com/chetansinghsajwan/odyssey/backend/internal/workspaces"
)

// fixture is a user with a personal workspace, and the note service on the test database.
type fixture struct {
	// service is the note service under test.
	service *notes.Service

	// workspaceID is the user's personal workspace.
	workspaceID uuid.UUID

	// userID is the user.
	userID uuid.UUID

	// otherUserID is a second user, who is not the author of the user's notes.
	otherUserID uuid.UUID
}

// newFixture signs up two fresh users and returns the first one's workspace.
func newFixture(t *testing.T) fixture {
	t.Helper()

	pool := testdb.Open(t)
	ctx := context.Background()
	service := accounts.New(pool)

	user, err := service.SignUp(ctx, uuid.NewString()+"@example.com", "a long enough password", "Ada", "Asia/Kolkata")
	if err != nil {
		t.Fatalf("SignUp: %v", err)
	}

	other, err := service.SignUp(ctx, uuid.NewString()+"@example.com", "a long enough password", "Bob", "Asia/Kolkata")
	if err != nil {
		t.Fatalf("SignUp: %v", err)
	}

	list, err := workspaces.NewStore(pool).ListForUser(ctx, user.ID)
	if err != nil || len(list) != 1 {
		t.Fatalf("ListForUser = %v, %v, want one workspace", list, err)
	}

	return fixture{service: notes.New(pool), workspaceID: list[0].ID, userID: user.ID, otherUserID: other.ID}
}

// at returns a time n days after a fixed day, so a test can place notes on known days.
func at(days int) *time.Time {
	moment := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC).AddDate(0, 0, days)

	return &moment
}

func TestListReturnsTheNewestFirstAndKeepsToTheRange(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	for day, body := range []string{"first", "second", "third"} {
		_, err := f.service.Create(ctx, f.workspaceID, f.userID, notes.NoteInput{Body: body, NotedAt: at(day)})
		if err != nil {
			t.Fatalf("Create(%q): %v", body, err)
		}
	}

	all, err := f.service.List(ctx, f.workspaceID, f.userID, nil, nil)
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	if len(all) != 3 || all[0].Body != "third" || all[2].Body != "first" {
		t.Fatalf("List = %v, want third, second, first", all)
	}

	// from is inclusive and to is exclusive, so this keeps only the second note.
	ranged, err := f.service.List(ctx, f.workspaceID, f.userID, at(1), at(2))
	if err != nil {
		t.Fatalf("List in a range: %v", err)
	}

	if len(ranged) != 1 || ranged[0].Body != "second" {
		t.Fatalf("List in a range = %v, want only the second note", ranged)
	}
}

func TestCreateWithoutATimeUsesNow(t *testing.T) {
	f := newFixture(t)

	note, err := f.service.Create(context.Background(), f.workspaceID, f.userID, notes.NoteInput{Body: "  now  "})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	if note.Body != "now" {
		t.Errorf("Body = %q, want it trimmed", note.Body)
	}

	if time.Since(note.NotedAt) > time.Minute {
		t.Errorf("NotedAt = %v, want about now", note.NotedAt)
	}
}

func TestCreateRejectsAnEmptyOrTooLongNote(t *testing.T) {
	f := newFixture(t)

	for name, body := range map[string]string{"empty": "   ", "too long": strings.Repeat("a", 20001)} {
		_, err := f.service.Create(context.Background(), f.workspaceID, f.userID, notes.NoteInput{Body: body})

		var noteError *notes.Error
		if !errors.As(err, &noteError) || noteError.Kind != notes.KindInvalid {
			t.Errorf("Create(%s) error = %v, want an invalid error", name, err)
		}
	}
}

func TestUpdateChangesTheBodyAndTime(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	note, err := f.service.Create(ctx, f.workspaceID, f.userID, notes.NoteInput{Body: "draft", NotedAt: at(0)})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	changed, err := f.service.Update(ctx, f.workspaceID, f.userID, note.ID, notes.NoteInput{Body: "final", NotedAt: at(5)})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}

	if changed.Body != "final" || !changed.NotedAt.Equal(*at(5)) {
		t.Errorf("Update = %+v, want the new body and time", changed)
	}
}

func TestAnotherUserCannotSeeChangeOrDeleteANote(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	note, err := f.service.Create(ctx, f.workspaceID, f.userID, notes.NoteInput{Body: "private"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	list, err := f.service.List(ctx, f.workspaceID, f.otherUserID, nil, nil)
	if err != nil || len(list) != 0 {
		t.Errorf("List as another user = %v, %v, want nothing", list, err)
	}

	_, err = f.service.Update(ctx, f.workspaceID, f.otherUserID, note.ID, notes.NoteInput{Body: "taken"})
	assertNotFound(t, "Update", err)

	assertNotFound(t, "Delete", f.service.Delete(ctx, f.workspaceID, f.otherUserID, note.ID))
}

func TestDeleteRemovesTheNote(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	note, err := f.service.Create(ctx, f.workspaceID, f.userID, notes.NoteInput{Body: "gone"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	err = f.service.Delete(ctx, f.workspaceID, f.userID, note.ID)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}

	list, err := f.service.List(ctx, f.workspaceID, f.userID, nil, nil)
	if err != nil || len(list) != 0 {
		t.Errorf("List after Delete = %v, %v, want nothing", list, err)
	}

	assertNotFound(t, "a second Delete", f.service.Delete(ctx, f.workspaceID, f.userID, note.ID))
}

// assertNotFound fails the test unless err is a not-found error.
func assertNotFound(t *testing.T, what string, err error) {
	t.Helper()

	var noteError *notes.Error
	if !errors.As(err, &noteError) || noteError.Kind != notes.KindNotFound {
		t.Errorf("%s error = %v, want a not-found error", what, err)
	}
}
