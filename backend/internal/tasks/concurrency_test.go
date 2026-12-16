package tasks_test

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/chetansinghsajwan/odyssey/backend/internal/tasks"
)

// race runs the functions at the same moment and returns their errors in order.
func race(fns ...func() error) []error {
	var (
		wg      sync.WaitGroup
		errs    = make([]error, len(fns))
		release = make(chan struct{})
	)

	for i, fn := range fns {
		wg.Add(1)

		go func() {
			defer wg.Done()

			<-release

			errs[i] = fn()
		}()
	}

	close(release)
	wg.Wait()

	return errs
}

// wantOneSuccess checks that exactly one of the errors is nil and the other is of the given kind.
func wantOneSuccess(t *testing.T, label string, errs []error, kind tasks.Kind) {
	t.Helper()

	var failed []error

	for _, err := range errs {
		if err != nil {
			failed = append(failed, err)
		}
	}

	if len(failed) != len(errs)-1 {
		t.Fatalf("%s: errors = %v, want exactly one success", label, errs)
	}

	for _, err := range failed {
		wantKind(t, label, err, kind)
	}
}

// TestParentLoopRace checks that two updates that would each be fine alone but loop together
// cannot both succeed.
func TestParentLoopRace(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	for range 5 {
		a, b := f.mustCreate(t, f.input("a")), f.mustCreate(t, f.input("b"))

		aUnderB, bUnderA := f.input("a"), f.input("b")
		aUnderB.ParentID, bUnderA.ParentID = &b.ID, &a.ID

		errs := race(
			func() error { _, err := f.service.UpdateTask(ctx, f.workspaceID, a.ID, aUnderB); return err },
			func() error { _, err := f.service.UpdateTask(ctx, f.workspaceID, b.ID, bUnderA); return err },
		)
		wantOneSuccess(t, "parent loop", errs, tasks.KindInvalid)
	}
}

// TestDependencyLoopRace checks that a to b and b to a cannot both be added.
func TestDependencyLoopRace(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	for range 5 {
		a, b := f.mustCreate(t, f.input("a")), f.mustCreate(t, f.input("b"))

		errs := race(
			func() error {
				_, err := f.service.CreateDependency(ctx, f.workspaceID, tasks.DependencyInput{PredecessorID: a.ID, SuccessorID: b.ID})
				return err
			},
			func() error {
				_, err := f.service.CreateDependency(ctx, f.workspaceID, tasks.DependencyInput{PredecessorID: b.ID, SuccessorID: a.ID})
				return err
			},
		)
		wantOneSuccess(t, "dependency loop", errs, tasks.KindInvalid)
	}
}

// TestStatusDeleteRacesTaskCreate checks that a task is never created in a status that is deleted
// at the same time: one of the two fails.
func TestStatusDeleteRacesTaskCreate(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	for i := range 5 {
		status, err := f.service.CreateStatus(ctx, f.workspaceID, tasks.StatusInput{Name: "temp " + string(rune('a'+i)), Category: "to_do", Position: 9})
		if err != nil {
			t.Fatalf("CreateStatus: %v", err)
		}

		in := f.input("racing")
		in.StatusID = status.ID

		errs := race(
			func() error { return f.service.DeleteStatus(ctx, f.workspaceID, status.ID) },
			func() error { _, err := f.service.CreateTask(ctx, f.workspaceID, in); return err },
		)

		// The delete loses with a conflict, the create loses with an invalid status.
		successes := 0

		for _, err := range errs {
			var taskErr *tasks.Error

			switch {
			case err == nil:
				successes++
			case !errors.As(err, &taskErr) || taskErr.Kind != tasks.KindConflict && taskErr.Kind != tasks.KindInvalid:
				t.Errorf("status delete or task create failed with %v, want a conflict or an invalid error", err)
			}
		}

		if successes != 1 {
			t.Fatalf("errors = %v, want exactly one success", errs)
		}
	}
}

// TestUpdateTaskDetectsALostUpdate checks that an update that carries a stale updatedAt gets a
// conflict and changes nothing, and that an update without one still goes through.
func TestUpdateTaskDetectsALostUpdate(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	original := f.mustCreate(t, f.input("original"))

	mine := f.input("mine")
	mine.ExpectedUpdatedAt = &original.UpdatedAt

	first, err := f.service.UpdateTask(ctx, f.workspaceID, original.ID, mine)
	if err != nil || first.Title != "mine" {
		t.Fatalf("UpdateTask with the current updatedAt = %+v, %v, want it to succeed", first, err)
	}

	stale := f.input("stale")
	stale.ExpectedUpdatedAt = &original.UpdatedAt

	_, err = f.service.UpdateTask(ctx, f.workspaceID, original.ID, stale)
	wantKind(t, "stale update", err, tasks.KindConflict)

	if got := f.mustGet(t, original.ID); got.Title != "mine" || !got.UpdatedAt.Equal(first.UpdatedAt) {
		t.Errorf("task after the stale update = %+v, want it unchanged", got)
	}

	// The same instant with extra nanoseconds is the same to Postgres, which keeps microseconds.
	exact := first.UpdatedAt.Add(500 * time.Nanosecond)
	again := f.input("again")
	again.ExpectedUpdatedAt = &exact

	_, err = f.service.UpdateTask(ctx, f.workspaceID, original.ID, again)
	if err != nil {
		t.Errorf("UpdateTask with the time to the microsecond: %v", err)
	}

	_, err = f.service.UpdateTask(ctx, f.workspaceID, original.ID, f.input("blind"))
	if err != nil {
		t.Errorf("UpdateTask without updatedAt: %v", err)
	}

	missing := f.input("missing")
	missing.ExpectedUpdatedAt = &original.UpdatedAt
	_, err = f.service.UpdateTask(ctx, f.workspaceID, uuid.New(), missing)
	wantKind(t, "missing task", err, tasks.KindNotFound)
}

// TestBulkUpdateNeedsOneConnectionEach checks that concurrent bulk updates finish on a pool of two
// connections. A request that held a connection for its transaction and asked the pool for a second
// one for each check would leave every connection waiting for another.
func TestBulkUpdateNeedsOneConnectionEach(t *testing.T) {
	f := newFixture(t)

	url := os.Getenv("TEST_DATABASE_URL")

	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}

	config.MaxConns = 2

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	small, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}

	defer small.Close()

	service := tasks.New(small)
	start, hours := kolkata(t, 14, 9), 8.0
	newStart := kolkata(t, 16, 9)
	tag := f.mustTag(t, "bulk")

	var batches [4][]uuid.UUID

	for i := range batches {
		for range 5 {
			in := f.input("task")
			in.StartsAt, in.DurationHours = &start, &hours
			in.AssigneeID = &f.userID
			batches[i] = append(batches[i], f.mustCreate(t, in).ID)
		}
	}

	var fns []func() error

	for _, ids := range batches {
		fns = append(fns, func() error {
			_, err := service.BulkUpdateTasks(ctx, f.workspaceID, ids, tasks.BulkTaskChanges{
				StartsAt: &newStart, Priority: "high", AddTagIDs: []uuid.UUID{tag.ID},
			})

			return err
		})
	}

	for i, err := range race(fns...) {
		if err != nil {
			t.Errorf("bulk update %d: %v", i, err)
		}
	}
}
