package habits_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/odyssey/backend/internal/accounts"
	"github.com/chetansinghsajwan/odyssey/backend/internal/habits"
	"github.com/chetansinghsajwan/odyssey/backend/internal/testdb"
	"github.com/chetansinghsajwan/odyssey/backend/internal/workspaces"
)

// fixture is a user with a personal workspace, and the habit service on the test database.
type fixture struct {
	// service is the habit service under test.
	service *habits.Service

	// workspaceID is the user's personal workspace.
	workspaceID uuid.UUID

	// userID is the user.
	userID uuid.UUID

	// otherUserID is a second user, who owns none of the user's habits.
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

	return fixture{service: habits.New(pool), workspaceID: list[0].ID, userID: user.ID, otherUserID: other.ID}
}

// day returns the calendar day n days after a fixed day, at midnight UTC.
func day(n int) time.Time {
	return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, n)
}

// assertKind fails the test unless err is a habits error of the kind.
func assertKind(t *testing.T, what string, err error, kind habits.Kind) {
	t.Helper()

	var habitError *habits.Error
	if !errors.As(err, &habitError) || habitError.Kind != kind {
		t.Errorf("%s error = %v, want kind %d", what, err, kind)
	}
}

func TestTickAndUntickChangeTheDaysInTheRange(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	habit, err := f.service.Create(ctx, f.workspaceID, f.userID, "  Read  ")
	if err != nil || habit.Name != "Read" {
		t.Fatalf("Create = %+v, %v, want the trimmed name", habit, err)
	}

	for _, n := range []int{0, 1, 1, 9} {
		err = f.service.Tick(ctx, f.workspaceID, f.userID, habit.ID, day(n))
		if err != nil {
			t.Fatalf("Tick(%d): %v", n, err)
		}
	}

	list, err := f.service.List(ctx, f.workspaceID, f.userID, day(0), day(6))
	if err != nil || len(list) != 1 {
		t.Fatalf("List = %v, %v, want one habit", list, err)
	}

	// Day 9 is outside the range and day 1 was ticked twice, which counts once.
	if len(list[0].DoneOn) != 2 || !list[0].DoneOn[0].Equal(day(0)) || !list[0].DoneOn[1].Equal(day(1)) {
		t.Errorf("DoneOn = %v, want days 0 and 1", list[0].DoneOn)
	}

	err = f.service.Untick(ctx, f.workspaceID, f.userID, habit.ID, day(0))
	if err != nil {
		t.Fatalf("Untick: %v", err)
	}

	list, _ = f.service.List(ctx, f.workspaceID, f.userID, day(0), day(6))
	if len(list[0].DoneOn) != 1 || !list[0].DoneOn[0].Equal(day(1)) {
		t.Errorf("DoneOn after Untick = %v, want day 1", list[0].DoneOn)
	}
}

func TestCreateRejectsABadOrDuplicateName(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	_, err := f.service.Create(ctx, f.workspaceID, f.userID, "  ")
	assertKind(t, "Create an empty name", err, habits.KindInvalid)

	_, err = f.service.Create(ctx, f.workspaceID, f.userID, "Run")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	_, err = f.service.Create(ctx, f.workspaceID, f.userID, "run")
	assertKind(t, "Create a duplicate", err, habits.KindConflict)

	// Another user can use the same name.
	_, err = f.service.Create(ctx, f.workspaceID, f.otherUserID, "Run")
	if err != nil {
		t.Errorf("Create the same name as another user: %v", err)
	}
}

func TestAnotherUserCannotTouchAHabit(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	habit, err := f.service.Create(ctx, f.workspaceID, f.userID, "Stretch")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	assertKind(t, "Tick", f.service.Tick(ctx, f.workspaceID, f.otherUserID, habit.ID, day(0)), habits.KindNotFound)
	assertKind(t, "Untick", f.service.Untick(ctx, f.workspaceID, f.otherUserID, habit.ID, day(0)), habits.KindNotFound)
	assertKind(t, "Rename", f.service.Rename(ctx, f.workspaceID, f.otherUserID, habit.ID, "Mine"), habits.KindNotFound)
	assertKind(t, "Delete", f.service.Delete(ctx, f.workspaceID, f.otherUserID, habit.ID), habits.KindNotFound)

	list, err := f.service.List(ctx, f.workspaceID, f.otherUserID, day(0), day(6))
	if err != nil || len(list) != 0 {
		t.Errorf("List as another user = %v, %v, want nothing", list, err)
	}
}

func TestRenameAndDelete(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	habit, _ := f.service.Create(ctx, f.workspaceID, f.userID, "Water")

	err := f.service.Rename(ctx, f.workspaceID, f.userID, habit.ID, "Drink water")
	if err != nil {
		t.Fatalf("Rename: %v", err)
	}

	list, _ := f.service.List(ctx, f.workspaceID, f.userID, day(0), day(6))
	if len(list) != 1 || list[0].Name != "Drink water" {
		t.Errorf("List after Rename = %v, want the new name", list)
	}

	err = f.service.Delete(ctx, f.workspaceID, f.userID, habit.ID)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}

	list, _ = f.service.List(ctx, f.workspaceID, f.userID, day(0), day(6))
	if len(list) != 0 {
		t.Errorf("List after Delete = %v, want nothing", list)
	}

	assertKind(t, "Tick a deleted habit", f.service.Tick(ctx, f.workspaceID, f.userID, habit.ID, day(0)), habits.KindNotFound)
}
