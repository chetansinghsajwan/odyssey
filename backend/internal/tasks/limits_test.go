package tasks_test

import (
	"context"
	"math"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/odyssey/backend/internal/tasks"
)

// TestInputLimits checks that text and numbers beyond the limits are answered with an invalid
// error, never a server error, and that the limits themselves are allowed.
func TestInputLimits(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	start := kolkata(t, 14, 9)
	over, under, nan, inf := 1000000.0, -0.01, math.NaN(), math.Inf(1)
	top, zero := 999999.99, 0.0

	tooManyTags := make([]uuid.UUID, 51)
	for i := range tooManyTags {
		tooManyTags[i] = uuid.New()
	}

	bad := []struct {
		name string
		edit func(in *tasks.TaskInput)
	}{
		{"title too long", func(in *tasks.TaskInput) { in.Title = strings.Repeat("a", 301) }},
		{"title too long in letters", func(in *tasks.TaskInput) { in.Title = strings.Repeat("é", 301) }},
		{"description too long", func(in *tasks.TaskInput) { in.Description = strings.Repeat("a", 20001) }},
		{"too many tags", func(in *tasks.TaskInput) { in.TagIDs = tooManyTags }},
		{"duration over the limit", func(in *tasks.TaskInput) { in.DurationHours = &over }},
		{"duration over the limit with a start", func(in *tasks.TaskInput) { in.StartsAt, in.DurationHours = &start, &over }},
		{"negative duration without a start", func(in *tasks.TaskInput) { in.DurationHours = &under }},
		{"duration NaN", func(in *tasks.TaskInput) { in.DurationHours = &nan }},
		{"duration infinite", func(in *tasks.TaskInput) { in.DurationHours = &inf }},
		// The largest duration is valid, but no calendar has that much working time to search.
		{"duration the calendar cannot hold", func(in *tasks.TaskInput) { in.StartsAt, in.DurationHours = &start, &top }},
	}

	for _, c := range bad {
		in := f.input("task")
		c.edit(&in)

		_, err := f.service.CreateTask(ctx, f.workspaceID, in)
		wantKind(t, c.name, err, tasks.KindInvalid)
	}

	good := f.input(strings.Repeat("é", 300))
	good.Description = strings.Repeat("a", 20000)
	good.DurationHours = &top

	task, err := f.service.CreateTask(ctx, f.workspaceID, good)
	if err != nil || task.DurationHours == nil || *task.DurationHours != top {
		t.Fatalf("CreateTask at the limits = %+v, %v, want it to succeed", task, err)
	}

	atZero := f.input("zero")
	atZero.DurationHours = &zero

	_, err = f.service.UpdateTask(ctx, f.workspaceID, task.ID, atZero)
	if err != nil {
		t.Errorf("UpdateTask with a duration of 0: %v", err)
	}

	_, err = f.service.UpdateTask(ctx, f.workspaceID, task.ID, func() tasks.TaskInput {
		in := f.input("task")
		in.Title = strings.Repeat("a", 301)

		return in
	}())
	wantKind(t, "update with a long title", err, tasks.KindInvalid)
}

// TestLagLimits checks the range of a dependency's lag.
func TestLagLimits(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	a, b, c := f.mustCreate(t, f.input("a")), f.mustCreate(t, f.input("b")), f.mustCreate(t, f.input("c"))

	for _, lag := range []float64{1000000, -1000000, math.NaN(), math.Inf(-1)} {
		_, err := f.service.CreateDependency(ctx, f.workspaceID, tasks.DependencyInput{PredecessorID: a.ID, SuccessorID: b.ID, LagHours: lag})
		wantKind(t, "lag out of range", err, tasks.KindInvalid)
	}

	// The two limits are on different task pairs, so neither is a duplicate of the other.
	for i, lag := range []float64{999999.99, -999999.99} {
		pair := []tasks.Task{b, c}[i]

		_, err := f.service.CreateDependency(ctx, f.workspaceID, tasks.DependencyInput{PredecessorID: a.ID, SuccessorID: pair.ID, LagHours: lag})
		if err != nil {
			t.Errorf("CreateDependency with a lag of %v: %v", lag, err)
		}
	}
}

// TestNameLimits checks that a status or tag name over 100 characters is invalid.
func TestNameLimits(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	long, fits := strings.Repeat("a", 101), strings.Repeat("a", 100)

	_, err := f.service.CreateTag(ctx, f.workspaceID, long)
	wantKind(t, "long tag name", err, tasks.KindInvalid)

	_, err = f.service.CreateTag(ctx, f.workspaceID, fits)
	if err != nil {
		t.Errorf("CreateTag with 100 characters: %v", err)
	}

	_, err = f.service.CreateStatus(ctx, f.workspaceID, tasks.StatusInput{Name: long, Category: "to_do"})
	wantKind(t, "long status name", err, tasks.KindInvalid)

	_, err = f.service.UpdateStatus(ctx, f.workspaceID, f.statuses["To do"], tasks.StatusInput{Name: long, Category: "to_do"})
	wantKind(t, "long status name on update", err, tasks.KindInvalid)

	_, err = f.service.CreateStatus(ctx, f.workspaceID, tasks.StatusInput{Name: fits, Category: "to_do"})
	if err != nil {
		t.Errorf("CreateStatus with 100 characters: %v", err)
	}
}
