package tasks_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/odyssey/backend/internal/tasks"
	"github.com/chetansinghsajwan/odyssey/backend/internal/testdb"
)

// taskIDs returns the IDs of the tasks, in order.
func taskIDs(list ...tasks.Task) []uuid.UUID {
	ids := make([]uuid.UUID, len(list))
	for i, task := range list {
		ids[i] = task.ID
	}

	return ids
}

// mustGet reads a task and fails the test if it cannot.
func (f fixture) mustGet(t *testing.T, id uuid.UUID) tasks.Task {
	t.Helper()

	task, err := f.service.GetTask(context.Background(), f.workspaceID, id)
	if err != nil {
		t.Fatalf("GetTask(%s): %v", id, err)
	}

	return task
}

// mustTag creates a tag and fails the test if it cannot.
func (f fixture) mustTag(t *testing.T, name string) tasks.Tag {
	t.Helper()

	tag, err := f.service.CreateTag(context.Background(), f.workspaceID, name)
	if err != nil {
		t.Fatalf("CreateTag(%q): %v", name, err)
	}

	return tag
}

// wantMessage checks that an error's text contains the given text.
func wantMessage(t *testing.T, label string, err error, contains string) {
	t.Helper()

	if err == nil || !strings.Contains(err.Error(), contains) {
		t.Errorf("%s: err = %v, want it to contain %q", label, err, contains)
	}
}

// TestBulkUpdateTasks checks that the changes reach every task and that the result follows the
// order of the IDs.
func TestBulkUpdateTasks(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	a, b, c := f.mustCreate(t, f.input("a")), f.mustCreate(t, f.input("b")), f.mustCreate(t, f.input("c"))
	outside := f.mustCreate(t, f.input("outside"))
	inProgress := f.statuses["In progress"]

	updated, err := f.service.BulkUpdateTasks(ctx, f.workspaceID, taskIDs(c, a, b), tasks.BulkTaskChanges{
		StatusID: &inProgress, Priority: "urgent", AssigneeID: &f.userID,
	})
	if err != nil {
		t.Fatalf("BulkUpdateTasks: %v", err)
	}

	if got := taskIDs(updated...); !slices.Equal(got, taskIDs(c, a, b)) {
		t.Fatalf("result order = %v, want the order of the IDs %v", got, taskIDs(c, a, b))
	}

	for _, task := range updated {
		if task.StatusID != inProgress || task.Priority != "urgent" || task.AssigneeID == nil || *task.AssigneeID != f.userID {
			t.Errorf("task %q = %+v, want in progress, urgent, assigned", task.Title, task)
		}

		stored := f.mustGet(t, task.ID)
		if stored.Priority != "urgent" || stored.StatusID != inProgress {
			t.Errorf("task %q was not stored: %+v", task.Title, stored)
		}
	}

	if updated[0].Title != "c" || updated[1].Title != "a" {
		t.Errorf("titles = %q, %q, want them kept", updated[0].Title, updated[1].Title)
	}

	untouched := f.mustGet(t, outside.ID)
	if untouched.Priority != "none" || untouched.StatusID != f.statuses["To do"] || untouched.AssigneeID != nil {
		t.Errorf("a task outside the IDs changed: %+v", untouched)
	}

	cleared, err := f.service.BulkUpdateTasks(ctx, f.workspaceID, taskIDs(a, b), tasks.BulkTaskChanges{ClearAssignee: true})
	if err != nil {
		t.Fatalf("clear the assignee: %v", err)
	}

	for _, task := range cleared {
		if task.AssigneeID != nil || task.Priority != "urgent" {
			t.Errorf("task %q = %+v, want no assignee and the priority kept", task.Title, task)
		}
	}

	if f.mustGet(t, c.ID).AssigneeID == nil {
		t.Error("a task outside the IDs lost its assignee")
	}
}

// TestBulkUpdateTasksTags checks that adding is a union and removing is a difference.
func TestBulkUpdateTasksTags(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	red, blue, green := f.mustTag(t, "red"), f.mustTag(t, "blue"), f.mustTag(t, "green")

	withRed := f.input("with red")
	withRed.TagIDs = []uuid.UUID{red.ID}

	a, b := f.mustCreate(t, withRed), f.mustCreate(t, f.input("none"))

	added, err := f.service.BulkUpdateTasks(ctx, f.workspaceID, taskIDs(a, b), tasks.BulkTaskChanges{
		AddTagIDs: []uuid.UUID{red.ID, blue.ID, blue.ID},
	})
	if err != nil {
		t.Fatalf("add tags: %v", err)
	}

	for _, task := range added {
		if len(task.TagIDs) != 2 || !slices.Contains(task.TagIDs, red.ID) || !slices.Contains(task.TagIDs, blue.ID) {
			t.Errorf("task %q tags = %v, want red and blue once each", task.Title, task.TagIDs)
		}
	}

	removed, err := f.service.BulkUpdateTasks(ctx, f.workspaceID, taskIDs(a, b), tasks.BulkTaskChanges{
		AddTagIDs: []uuid.UUID{green.ID}, RemoveTagIDs: []uuid.UUID{red.ID},
	})
	if err != nil {
		t.Fatalf("add and remove tags: %v", err)
	}

	for _, task := range removed {
		if len(task.TagIDs) != 2 || !slices.Contains(task.TagIDs, blue.ID) || !slices.Contains(task.TagIDs, green.ID) {
			t.Errorf("task %q tags = %v, want blue and green", task.Title, task.TagIDs)
		}
	}

	_, err = f.service.BulkUpdateTasks(ctx, f.workspaceID, taskIDs(a), tasks.BulkTaskChanges{RemoveTagIDs: []uuid.UUID{blue.ID, blue.ID}})
	if err != nil {
		t.Fatalf("remove a tag twice in one request: %v", err)
	}

	_, err = f.service.BulkUpdateTasks(ctx, f.workspaceID, taskIDs(a), tasks.BulkTaskChanges{AddTagIDs: []uuid.UUID{uuid.New()}})
	wantKind(t, "unknown tag to add", err, tasks.KindInvalid)

	_, err = f.service.BulkUpdateTasks(ctx, f.workspaceID, taskIDs(a), tasks.BulkTaskChanges{RemoveTagIDs: []uuid.UUID{uuid.New()}})
	wantKind(t, "unknown tag to remove", err, tasks.KindInvalid)

	_, err = f.service.BulkUpdateTasks(ctx, f.workspaceID, taskIDs(a), tasks.BulkTaskChanges{
		AddTagIDs: []uuid.UUID{green.ID}, RemoveTagIDs: []uuid.UUID{green.ID},
	})
	wantKind(t, "tag both added and removed", err, tasks.KindInvalid)
}

// TestBulkUpdateTasksMovesTheSchedule checks that a new start moves each task's end with it: a task
// with a duration gets its end worked out again, a task with a pinned end moves the end by the same
// amount, and a task with no schedule only gets the start.
func TestBulkUpdateTasksMovesTheSchedule(t *testing.T) {
	f := newFixture(t)

	// Monday 14 December 2026, 09:00: 16 working hours end on Tuesday at 17:00.
	start, hours := kolkata(t, 14, 9), 16.0

	withDuration := f.input("with duration")
	withDuration.StartsAt, withDuration.DurationHours = &start, &hours

	// Monday 10:00 to Tuesday 12:00 is 7 + 3 = 10 hours of work.
	pinStart, pinEnd := kolkata(t, 14, 10), kolkata(t, 15, 12)

	pinned := f.input("pinned")
	pinned.StartsAt, pinned.EndsAt, pinned.IsEndPinned = &pinStart, &pinEnd, true

	a, b, c := f.mustCreate(t, withDuration), f.mustCreate(t, pinned), f.mustCreate(t, f.input("unscheduled"))

	// Wednesday 16 December moves everything two days on.
	newStart := kolkata(t, 16, 10)

	updated, err := f.service.BulkUpdateTasks(context.Background(), f.workspaceID, taskIDs(a, b, c), tasks.BulkTaskChanges{StartsAt: &newStart})
	if err != nil {
		t.Fatalf("BulkUpdateTasks: %v", err)
	}

	for _, task := range updated {
		if task.StartsAt == nil || !task.StartsAt.Equal(newStart) {
			t.Errorf("task %q start = %v, want %v", task.Title, task.StartsAt, newStart)
		}
	}

	// 16 hours from Wednesday 10:00: 7 hours that day, 8 on Thursday, 1 on Friday.
	if got := updated[0]; got.EndsAt == nil || !got.EndsAt.Equal(kolkata(t, 18, 10)) || got.DurationHours == nil || *got.DurationHours != 16 || got.IsEndPinned {
		t.Errorf("task with a duration = %+v, want it to end Friday 10:00 after 16 hours", got)
	}

	if got := updated[1]; got.EndsAt == nil || !got.EndsAt.Equal(kolkata(t, 17, 12)) || got.DurationHours == nil || *got.DurationHours != 10 || !got.IsEndPinned {
		t.Errorf("pinned task = %+v, want the end moved to Thursday 12:00 and the duration kept", got)
	}

	if got := updated[2]; got.EndsAt != nil || got.DurationHours != nil {
		t.Errorf("unscheduled task = %+v, want only a start", got)
	}
}

// TestBulkMovingAPinnedTaskOverAWeekendKeepsItsDuration checks that a task with a pinned end keeps
// its length in working time when its start moves over a weekend: the end follows the working
// calendar and does not shift by the days between.
func TestBulkMovingAPinnedTaskOverAWeekendKeepsItsDuration(t *testing.T) {
	f := newFixture(t)

	// Monday 14 December 09:00 to Tuesday 15 December 17:00 is 16 working hours.
	start, end := kolkata(t, 14, 9), kolkata(t, 15, 17)

	in := f.input("pinned")
	in.StartsAt, in.EndsAt, in.IsEndPinned = &start, &end, true
	task := f.mustCreate(t, in)

	if task.DurationHours == nil || *task.DurationHours != 16 {
		t.Fatalf("duration before the move = %v, want 16", task.DurationHours)
	}

	// Friday 18 December: 8 hours that day and 8 on Monday 21 December.
	friday := kolkata(t, 18, 9)

	updated, err := f.service.BulkUpdateTasks(context.Background(), f.workspaceID, taskIDs(task), tasks.BulkTaskChanges{StartsAt: &friday})
	if err != nil {
		t.Fatalf("BulkUpdateTasks: %v", err)
	}

	got := updated[0]
	if got.DurationHours == nil || *got.DurationHours != 16 || !got.IsEndPinned ||
		got.EndsAt == nil || !got.EndsAt.Equal(kolkata(t, 21, 17)) {
		t.Errorf("moved task = %+v, want 16 hours, still pinned, ending Monday 21 December 17:00", got)
	}
}

// TestBulkUpdateTasksIsAllOrNothing checks that a missing task, or a task that breaks a rule, leaves
// every other task as it was.
func TestBulkUpdateTasksIsAllOrNothing(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	pool := testdb.Open(t)

	start, hours := kolkata(t, 14, 9), 8.0

	scheduled := f.input("scheduled")
	scheduled.StartsAt, scheduled.DurationHours = &start, &hours

	good, broken := f.mustCreate(t, scheduled), f.mustCreate(t, scheduled)

	// A pinned end with no end cannot be made through the API, so it is put in the row directly.
	_, err := pool.Exec(ctx,
		`UPDATE tasks SET title = 'Broken', is_end_pinned = TRUE, ends_at = NULL WHERE id = $1`, broken.ID)
	if err != nil {
		t.Fatal(err)
	}

	goodBefore, brokenBefore := f.mustGet(t, good.ID), f.mustGet(t, broken.ID)
	inProgress, newStart := f.statuses["In progress"], kolkata(t, 16, 9)

	cases := []struct {
		name    string
		ids     []uuid.UUID
		kind    tasks.Kind
		message string
	}{
		{"missing ID", []uuid.UUID{good.ID, uuid.New()}, tasks.KindNotFound, "does not exist"},
		{"task that breaks a rule", []uuid.UUID{good.ID, broken.ID}, tasks.KindInvalid, `"Broken"`},
	}

	for _, c := range cases {
		_, err := f.service.BulkUpdateTasks(ctx, f.workspaceID, c.ids, tasks.BulkTaskChanges{
			StatusID: &inProgress, Priority: "high", StartsAt: &newStart,
		})
		wantKind(t, c.name, err, c.kind)
		wantMessage(t, c.name, err, c.message)

		after := f.mustGet(t, good.ID)
		if after.StatusID != goodBefore.StatusID || after.Priority != goodBefore.Priority ||
			!after.StartsAt.Equal(*goodBefore.StartsAt) || !after.UpdatedAt.Equal(goodBefore.UpdatedAt) {
			t.Errorf("%s: the good task changed: %+v, want %+v", c.name, after, goodBefore)
		}
	}

	if after := f.mustGet(t, broken.ID); after.StatusID != brokenBefore.StatusID || after.Priority != brokenBefore.Priority {
		t.Errorf("the broken task changed: %+v", after)
	}
}

// TestBulkTasksStayInTheirWorkspace checks that a task of another workspace is not found, whatever
// the operation, and is not touched.
func TestBulkTasksStayInTheirWorkspace(t *testing.T) {
	f := newFixture(t)
	other := newFixture(t)
	ctx := context.Background()

	mine, theirs := f.mustCreate(t, f.input("mine")), other.mustCreate(t, other.input("theirs"))

	_, err := f.service.BulkUpdateTasks(ctx, f.workspaceID, taskIDs(mine, theirs), tasks.BulkTaskChanges{Priority: "urgent"})
	wantKind(t, "update", err, tasks.KindNotFound)

	wantKind(t, "delete", f.service.BulkDeleteTasks(ctx, f.workspaceID, taskIDs(mine, theirs)), tasks.KindNotFound)

	if got := f.mustGet(t, mine.ID); got.Priority != "none" {
		t.Errorf("my task = %+v, want it unchanged", got)
	}

	if got := other.mustGet(t, theirs.ID); got.Priority != "none" {
		t.Errorf("their task = %+v, want it unchanged and still there", got)
	}
}

// TestBulkTasksRejectBadRequests checks the rules on the IDs and on the changes.
func TestBulkTasksRejectBadRequests(t *testing.T) {
	f := newFixture(t)
	other := newFixture(t)
	ctx := context.Background()

	task := f.mustCreate(t, f.input("task"))
	one := taskIDs(task)

	tooMany := make([]uuid.UUID, 201)
	for i := range tooMany {
		tooMany[i] = uuid.New()
	}

	changes := tasks.BulkTaskChanges{Priority: "low"}

	idCases := []struct {
		name string
		ids  []uuid.UUID
	}{
		{"no IDs", nil},
		{"empty IDs", []uuid.UUID{}},
		{"201 IDs", tooMany},
		{"a duplicate ID", []uuid.UUID{task.ID, task.ID}},
	}

	for _, c := range idCases {
		_, err := f.service.BulkUpdateTasks(ctx, f.workspaceID, c.ids, changes)
		wantKind(t, "update with "+c.name, err, tasks.KindInvalid)

		wantKind(t, "delete with "+c.name, f.service.BulkDeleteTasks(ctx, f.workspaceID, c.ids), tasks.KindInvalid)
	}

	// Exactly 200 IDs is allowed: they are all unknown, so the request fails as not found.
	_, err := f.service.BulkUpdateTasks(ctx, f.workspaceID, tooMany[:200], changes)
	wantKind(t, "200 IDs", err, tasks.KindNotFound)

	inProgress, unknown, foreignStatus := f.statuses["In progress"], uuid.New(), other.statuses["To do"]

	changeCases := []struct {
		name    string
		changes tasks.BulkTaskChanges
	}{
		{"no changes", tasks.BulkTaskChanges{}},
		{"only empty lists", tasks.BulkTaskChanges{AddTagIDs: []uuid.UUID{}, RemoveTagIDs: []uuid.UUID{}}},
		{"assignee and clear assignee", tasks.BulkTaskChanges{AssigneeID: &f.userID, ClearAssignee: true}},
		{"bad priority", tasks.BulkTaskChanges{Priority: "huge"}},
		{"unknown status", tasks.BulkTaskChanges{StatusID: &unknown}},
		{"status of another workspace", tasks.BulkTaskChanges{StatusID: &foreignStatus}},
		{"assignee outside the workspace", tasks.BulkTaskChanges{AssigneeID: &other.userID}},
	}

	for _, c := range changeCases {
		_, err := f.service.BulkUpdateTasks(ctx, f.workspaceID, one, c.changes)
		wantKind(t, c.name, err, tasks.KindInvalid)
	}

	if got := f.mustGet(t, task.ID); got.Priority != "none" || got.StatusID == inProgress {
		t.Errorf("task = %+v, want it unchanged after every refused request", got)
	}
}

// TestBulkDeleteTasks checks that tasks go with their subtasks and dependencies, that naming a
// parent and its subtask together works, and that one missing ID removes nothing.
func TestBulkDeleteTasks(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	parent := f.mustCreate(t, f.input("parent"))

	childInput := f.input("child")
	childInput.ParentID = &parent.ID
	child := f.mustCreate(t, childInput)

	lone, kept := f.mustCreate(t, f.input("lone")), f.mustCreate(t, f.input("kept"))

	_, err := f.service.CreateDependency(ctx, f.workspaceID, tasks.DependencyInput{PredecessorID: child.ID, SuccessorID: kept.ID})
	if err != nil {
		t.Fatalf("CreateDependency: %v", err)
	}

	wantKind(t, "missing ID", f.service.BulkDeleteTasks(ctx, f.workspaceID, []uuid.UUID{parent.ID, uuid.New()}), tasks.KindNotFound)

	list, err := f.service.ListTasks(ctx, f.workspaceID)
	if err != nil || len(list) != 4 {
		t.Fatalf("tasks after a refused delete = %d, %v, want all 4", len(list), err)
	}

	err = f.service.BulkDeleteTasks(ctx, f.workspaceID, taskIDs(parent, child, lone))
	if err != nil {
		t.Fatalf("BulkDeleteTasks: %v", err)
	}

	list, err = f.service.ListTasks(ctx, f.workspaceID)
	if err != nil || len(list) != 1 || list[0].ID != kept.ID {
		t.Fatalf("tasks after delete = %v, %v, want only the kept task", list, err)
	}

	dependencies, err := f.service.ListDependencies(ctx, f.workspaceID)
	if err != nil || len(dependencies) != 0 {
		t.Fatalf("dependencies after delete = %v, %v, want none", dependencies, err)
	}

	wantKind(t, "delete again", f.service.BulkDeleteTasks(ctx, f.workspaceID, taskIDs(lone)), tasks.KindNotFound)
}
