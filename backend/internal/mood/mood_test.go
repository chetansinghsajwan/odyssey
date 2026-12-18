package mood_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/odyssey/backend/internal/accounts"
	"github.com/chetansinghsajwan/odyssey/backend/internal/mood"
	"github.com/chetansinghsajwan/odyssey/backend/internal/testdb"
	"github.com/chetansinghsajwan/odyssey/backend/internal/workspaces"
)

// fixture is a user with a personal workspace, and the mood service on the test database.
type fixture struct {
	// service is the mood service under test.
	service *mood.Service

	// workspaceID is the user's personal workspace.
	workspaceID uuid.UUID

	// userID is the user.
	userID uuid.UUID

	// otherUserID is a second user, who wrote none of the user's entries.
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

	return fixture{service: mood.New(pool), workspaceID: list[0].ID, userID: user.ID, otherUserID: other.ID}
}

// at returns a time n days after a fixed day.
func at(days int) *time.Time {
	moment := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC).AddDate(0, 0, days)

	return &moment
}

// assertKind fails the test unless err is a mood error of the kind.
func assertKind(t *testing.T, what string, err error, kind mood.Kind) {
	t.Helper()

	var moodError *mood.Error
	if !errors.As(err, &moodError) || moodError.Kind != kind {
		t.Errorf("%s error = %v, want kind %d", what, err, kind)
	}
}

func TestListReturnsTheNewestFirstAndKeepsToTheRange(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	for day, level := range []int{2, 4, 5} {
		_, err := f.service.Create(ctx, f.workspaceID, f.userID, mood.EntryInput{Level: level, LoggedAt: at(day)})
		if err != nil {
			t.Fatalf("Create(%d): %v", level, err)
		}
	}

	all, err := f.service.List(ctx, f.workspaceID, f.userID, nil, nil)
	if err != nil || len(all) != 3 || all[0].Level != 5 || all[2].Level != 2 {
		t.Fatalf("List = %v, %v, want levels 5, 4, 2", all, err)
	}

	ranged, err := f.service.List(ctx, f.workspaceID, f.userID, at(1), at(2))
	if err != nil || len(ranged) != 1 || ranged[0].Level != 4 {
		t.Fatalf("List in a range = %v, %v, want only level 4", ranged, err)
	}
}

func TestCreateRejectsABadLevelOrNote(t *testing.T) {
	f := newFixture(t)

	for name, in := range map[string]mood.EntryInput{
		"level 0":       {Level: 0},
		"level 6":       {Level: 6},
		"too long note": {Level: 3, Note: strings.Repeat("a", 1001)},
	} {
		_, err := f.service.Create(context.Background(), f.workspaceID, f.userID, in)
		assertKind(t, "Create "+name, err, mood.KindInvalid)
	}
}

func TestUpdateAndDeleteChangeOnlyTheAuthorsEntry(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	entry, err := f.service.Create(ctx, f.workspaceID, f.userID, mood.EntryInput{Level: 3, Note: " ok "})
	if err != nil || entry.Note != "ok" {
		t.Fatalf("Create = %+v, %v, want the trimmed note", entry, err)
	}

	_, err = f.service.Update(ctx, f.workspaceID, f.otherUserID, entry.ID, mood.EntryInput{Level: 1})
	assertKind(t, "Update as another user", err, mood.KindNotFound)
	assertKind(t, "Delete as another user", f.service.Delete(ctx, f.workspaceID, f.otherUserID, entry.ID), mood.KindNotFound)

	changed, err := f.service.Update(ctx, f.workspaceID, f.userID, entry.ID, mood.EntryInput{Level: 5, Note: "great"})
	if err != nil || changed.Level != 5 || changed.Note != "great" {
		t.Fatalf("Update = %+v, %v, want level 5", changed, err)
	}

	err = f.service.Delete(ctx, f.workspaceID, f.userID, entry.ID)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}

	list, _ := f.service.List(ctx, f.workspaceID, f.userID, nil, nil)
	if len(list) != 0 {
		t.Errorf("List after Delete = %v, want nothing", list)
	}
}
