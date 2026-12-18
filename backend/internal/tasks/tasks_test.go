package tasks_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/odyssey/backend/internal/accounts"
	"github.com/chetansinghsajwan/odyssey/backend/internal/projects"
	"github.com/chetansinghsajwan/odyssey/backend/internal/tasks"
	"github.com/chetansinghsajwan/odyssey/backend/internal/testdb"
	"github.com/chetansinghsajwan/odyssey/backend/internal/workspaces"
)

// fixture is a user with a personal workspace, and the service that works on it.
type fixture struct {
	// service is the task service under test.
	service *tasks.Service

	// projects is the project service, which makes the projects tasks are linked to.
	projects *projects.Service

	// workspaceID is the user's personal workspace.
	workspaceID uuid.UUID

	// userID is the user.
	userID uuid.UUID

	// statuses are the preset statuses by name.
	statuses map[string]uuid.UUID
}

// newFixture signs up a fresh user in Asia/Kolkata and returns their workspace.
func newFixture(t *testing.T) fixture {
	t.Helper()

	pool := testdb.Open(t)
	ctx := context.Background()

	user, err := accounts.New(pool).SignUp(ctx, uuid.NewString()+"@example.com", "a long enough password", "Ada", "Asia/Kolkata")
	if err != nil {
		t.Fatalf("SignUp: %v", err)
	}

	list, err := workspaces.NewStore(pool).ListForUser(ctx, user.ID)
	if err != nil || len(list) != 1 {
		t.Fatalf("ListForUser = %v, %v, want one workspace", list, err)
	}

	f := fixture{service: tasks.New(pool), projects: projects.New(pool), workspaceID: list[0].ID, userID: user.ID, statuses: map[string]uuid.UUID{}}

	statuses, err := f.service.ListStatuses(ctx, f.workspaceID)
	if err != nil {
		t.Fatalf("ListStatuses: %v", err)
	}

	for _, status := range statuses {
		f.statuses[status.Name] = status.ID
	}

	return f
}

// input returns the smallest valid task input, in the To do status.
func (f fixture) input(title string) tasks.TaskInput {
	return tasks.TaskInput{Title: title, StatusID: f.statuses["To do"]}
}

// mustCreate creates a task and fails the test if it cannot.
func (f fixture) mustCreate(t *testing.T, in tasks.TaskInput) tasks.Task {
	t.Helper()

	task, err := f.service.CreateTask(context.Background(), f.workspaceID, in)
	if err != nil {
		t.Fatalf("CreateTask(%q): %v", in.Title, err)
	}

	return task
}

// wantKind checks that an error is a tasks.Error of the given kind.
func wantKind(t *testing.T, label string, err error, kind tasks.Kind) {
	t.Helper()

	var taskErr *tasks.Error
	if !errors.As(err, &taskErr) || taskErr.Kind != kind {
		t.Errorf("%s: err = %v, want a tasks.Error of kind %d", label, err, kind)
	}
}

// kolkata returns a moment in the Indian time zone, the zone the fixture's workspace uses.
func kolkata(t *testing.T, day, hour int) time.Time {
	t.Helper()

	location, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		t.Fatal(err)
	}

	return time.Date(2026, time.December, day, hour, 0, 0, 0, location)
}

// TestNewWorkspaceHasPresetStatuses checks the statuses a new workspace starts with.
func TestNewWorkspaceHasPresetStatuses(t *testing.T) {
	f := newFixture(t)

	statuses, err := f.service.ListStatuses(context.Background(), f.workspaceID)
	if err != nil {
		t.Fatal(err)
	}

	want := []struct{ name, category string }{
		{"Backlog", "to_do"},
		{"To do", "to_do"},
		{"In progress", "in_progress"},
		{"In review", "in_progress"},
		{"Done", "done"},
	}

	if len(statuses) != len(want) {
		t.Fatalf("got %d statuses, want %d", len(statuses), len(want))
	}

	for i, w := range want {
		if statuses[i].Name != w.name || statuses[i].Category != w.category {
			t.Errorf("status %d = %s (%s), want %s (%s)", i, statuses[i].Name, statuses[i].Category, w.name, w.category)
		}
	}
}

// TestStatusCrud checks adding, renaming and removing a status, and that a status with tasks
// cannot be removed.
func TestStatusCrud(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	status, err := f.service.CreateStatus(ctx, f.workspaceID, tasks.StatusInput{Name: "Blocked", Category: "in_progress", Position: 10})
	if err != nil {
		t.Fatalf("CreateStatus: %v", err)
	}

	_, err = f.service.CreateStatus(ctx, f.workspaceID, tasks.StatusInput{Name: "blocked", Category: "to_do"})
	wantKind(t, "duplicate name", err, tasks.KindConflict)

	_, err = f.service.CreateStatus(ctx, f.workspaceID, tasks.StatusInput{Name: "X", Category: "nope"})
	wantKind(t, "bad category", err, tasks.KindInvalid)

	renamed, err := f.service.UpdateStatus(ctx, f.workspaceID, status.ID, tasks.StatusInput{Name: "Waiting", Category: "in_progress", Position: 11})
	if err != nil || renamed.Name != "Waiting" {
		t.Fatalf("UpdateStatus = %+v, %v", renamed, err)
	}

	in := f.input("stuck")
	in.StatusID = status.ID
	f.mustCreate(t, in)

	wantKind(t, "status in use", f.service.DeleteStatus(ctx, f.workspaceID, status.ID), tasks.KindConflict)
	wantKind(t, "unknown status", f.service.DeleteStatus(ctx, f.workspaceID, uuid.New()), tasks.KindNotFound)

	err = f.service.DeleteStatus(ctx, f.workspaceID, f.statuses["Backlog"])
	if err != nil {
		t.Fatalf("DeleteStatus of an unused status: %v", err)
	}
}

// TestCreateTaskComputesTheEndFromTheDuration checks the design example: 16 hours from Monday 09:00
// on 8-hour days ends Tuesday 17:00.
func TestCreateTaskComputesTheEndFromTheDuration(t *testing.T) {
	f := newFixture(t)

	start := kolkata(t, 14, 9)
	hours := 16.0

	in := f.input("Plan")
	in.StartsAt = &start
	in.DurationHours = &hours

	task := f.mustCreate(t, in)

	if task.EndsAt == nil || !task.EndsAt.Equal(kolkata(t, 15, 17)) {
		t.Fatalf("end = %v, want Tuesday 17:00 in India", task.EndsAt)
	}

	if task.IsEndPinned {
		t.Error("IsEndPinned = true, want false")
	}
}

// TestPinnedEndComputesTheDuration checks that with a pinned end the duration follows from the end.
func TestPinnedEndComputesTheDuration(t *testing.T) {
	f := newFixture(t)

	start, end := kolkata(t, 18, 16), kolkata(t, 21, 12)

	in := f.input("Pinned")
	in.StartsAt, in.EndsAt, in.IsEndPinned = &start, &end, true

	task := f.mustCreate(t, in)

	// Friday 16:00 to 17:00 is 1 hour and Monday 09:00 to 12:00 is 3 hours.
	if task.DurationHours == nil || *task.DurationHours != 4 {
		t.Fatalf("duration = %v, want 4", task.DurationHours)
	}

	if !task.IsEndPinned {
		t.Error("IsEndPinned = false, want true")
	}
}

// TestScheduleRules checks the scheduling errors.
func TestScheduleRules(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	start, before := kolkata(t, 14, 9), kolkata(t, 13, 9)
	negative := -1.0

	cases := []struct {
		name string
		edit func(in *tasks.TaskInput)
	}{
		{"pinned without an end", func(in *tasks.TaskInput) { in.StartsAt, in.IsEndPinned = &start, true }},
		{"end before start", func(in *tasks.TaskInput) { in.StartsAt, in.EndsAt = &start, &before }},
		{"negative duration", func(in *tasks.TaskInput) { in.StartsAt, in.DurationHours = &start, &negative }},
	}

	for _, c := range cases {
		in := f.input(c.name)
		c.edit(&in)

		_, err := f.service.CreateTask(ctx, f.workspaceID, in)
		wantKind(t, c.name, err, tasks.KindInvalid)
	}
}

// TestTaskValidation checks the rules a task must follow.
func TestTaskValidation(t *testing.T) {
	f := newFixture(t)
	other := newFixture(t)
	ctx := context.Background()

	foreignTask := other.mustCreate(t, other.input("not yours"))

	cases := []struct {
		name string
		edit func(in *tasks.TaskInput)
	}{
		{"empty title", func(in *tasks.TaskInput) { in.Title = "  " }},
		{"bad priority", func(in *tasks.TaskInput) { in.Priority = "huge" }},
		{"unknown status", func(in *tasks.TaskInput) { in.StatusID = uuid.New() }},
		{"status of another workspace", func(in *tasks.TaskInput) { in.StatusID = other.statuses["To do"] }},
		{"parent of another workspace", func(in *tasks.TaskInput) { in.ParentID = &foreignTask.ID }},
		{"assignee outside the workspace", func(in *tasks.TaskInput) { in.AssigneeID = &other.userID }},
		{"unknown tag", func(in *tasks.TaskInput) { in.TagIDs = []uuid.UUID{uuid.New()} }},
	}

	for _, c := range cases {
		in := f.input("task")
		c.edit(&in)

		_, err := f.service.CreateTask(ctx, f.workspaceID, in)
		wantKind(t, c.name, err, tasks.KindInvalid)
	}
}

// TestTasksStayInTheirWorkspace checks that another workspace cannot read, change or delete a task.
func TestTasksStayInTheirWorkspace(t *testing.T) {
	f := newFixture(t)
	other := newFixture(t)
	ctx := context.Background()

	task := f.mustCreate(t, f.input("private"))

	_, err := other.service.GetTask(ctx, other.workspaceID, task.ID)
	wantKind(t, "get", err, tasks.KindNotFound)

	_, err = other.service.UpdateTask(ctx, other.workspaceID, task.ID, other.input("stolen"))
	wantKind(t, "update", err, tasks.KindNotFound)

	wantKind(t, "delete", other.service.DeleteTask(ctx, other.workspaceID, task.ID), tasks.KindNotFound)

	list, err := other.service.ListTasks(ctx, other.workspaceID)
	if err != nil || len(list) != 0 {
		t.Fatalf("ListTasks of the other workspace = %v, %v, want none", list, err)
	}
}

// TestUpdateTaskReplacesTheFields checks that an update changes every field and the tags.
func TestUpdateTaskReplacesTheFields(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	tag, err := f.service.CreateTag(ctx, f.workspaceID, "urgent-ish")
	if err != nil {
		t.Fatal(err)
	}

	task := f.mustCreate(t, f.input("before"))

	in := f.input("after")
	in.Description = "more detail"
	in.Priority = "high"
	in.AssigneeID = &f.userID
	in.StatusID = f.statuses["In progress"]
	in.TagIDs = []uuid.UUID{tag.ID, tag.ID}

	updated, err := f.service.UpdateTask(ctx, f.workspaceID, task.ID, in)
	if err != nil {
		t.Fatalf("UpdateTask: %v", err)
	}

	if updated.Title != "after" || updated.Priority != "high" || updated.StatusID != f.statuses["In progress"] ||
		updated.AssigneeID == nil || len(updated.TagIDs) != 1 || updated.UpdatedAt.Before(task.UpdatedAt) {
		t.Fatalf("updated = %+v", updated)
	}

	in.TagIDs = nil

	cleared, err := f.service.UpdateTask(ctx, f.workspaceID, task.ID, in)
	if err != nil || len(cleared.TagIDs) != 0 {
		t.Fatalf("clearing tags = %+v, %v", cleared, err)
	}
}

// TestSubtasksAndLoops checks that subtasks nest, that a loop is refused, and that deleting a
// task deletes its subtasks and their dependencies.
func TestSubtasksAndLoops(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	parent := f.mustCreate(t, f.input("parent"))

	childInput := f.input("child")
	childInput.ParentID = &parent.ID
	child := f.mustCreate(t, childInput)

	grandchildInput := f.input("grandchild")
	grandchildInput.ParentID = &child.ID
	grandchild := f.mustCreate(t, grandchildInput)

	other := f.mustCreate(t, f.input("other"))

	// Making the parent a subtask of its own grandchild would loop.
	loop := f.input("parent")
	loop.ParentID = &grandchild.ID
	_, err := f.service.UpdateTask(ctx, f.workspaceID, parent.ID, loop)
	wantKind(t, "loop through descendants", err, tasks.KindInvalid)

	self := f.input("parent")
	self.ParentID = &parent.ID
	_, err = f.service.UpdateTask(ctx, f.workspaceID, parent.ID, self)
	wantKind(t, "own parent", err, tasks.KindInvalid)

	_, err = f.service.CreateDependency(ctx, f.workspaceID, tasks.DependencyInput{PredecessorID: grandchild.ID, SuccessorID: other.ID})
	if err != nil {
		t.Fatalf("CreateDependency: %v", err)
	}

	err = f.service.DeleteTask(ctx, f.workspaceID, parent.ID)
	if err != nil {
		t.Fatalf("DeleteTask: %v", err)
	}

	list, err := f.service.ListTasks(ctx, f.workspaceID)
	if err != nil || len(list) != 1 || list[0].ID != other.ID {
		t.Fatalf("tasks after delete = %v, %v, want only the other task", list, err)
	}

	dependencies, err := f.service.ListDependencies(ctx, f.workspaceID)
	if err != nil || len(dependencies) != 0 {
		t.Fatalf("dependencies after delete = %v, %v, want none", dependencies, err)
	}
}

// TestDependencyRules checks the types, the lag, duplicates and loops of dependencies.
func TestDependencyRules(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	a := f.mustCreate(t, f.input("a"))
	b := f.mustCreate(t, f.input("b"))
	c := f.mustCreate(t, f.input("c"))

	dependency, err := f.service.CreateDependency(ctx, f.workspaceID, tasks.DependencyInput{
		PredecessorID: a.ID, SuccessorID: b.ID, Type: "start_to_start", LagHours: 4,
	})
	if err != nil || dependency.Type != "start_to_start" || dependency.LagHours != 4 {
		t.Fatalf("CreateDependency = %+v, %v", dependency, err)
	}

	_, err = f.service.CreateDependency(ctx, f.workspaceID, tasks.DependencyInput{PredecessorID: a.ID, SuccessorID: b.ID, Type: "start_to_start"})
	wantKind(t, "duplicate", err, tasks.KindConflict)

	_, err = f.service.CreateDependency(ctx, f.workspaceID, tasks.DependencyInput{PredecessorID: a.ID, SuccessorID: b.ID, Type: "sideways"})
	wantKind(t, "bad type", err, tasks.KindInvalid)

	_, err = f.service.CreateDependency(ctx, f.workspaceID, tasks.DependencyInput{PredecessorID: a.ID, SuccessorID: a.ID})
	wantKind(t, "self", err, tasks.KindInvalid)

	_, err = f.service.CreateDependency(ctx, f.workspaceID, tasks.DependencyInput{PredecessorID: a.ID, SuccessorID: uuid.New()})
	wantKind(t, "unknown task", err, tasks.KindInvalid)

	// a waits for nothing, b waits for a, c waits for b: making a wait for c would loop.
	_, err = f.service.CreateDependency(ctx, f.workspaceID, tasks.DependencyInput{PredecessorID: b.ID, SuccessorID: c.ID})
	if err != nil {
		t.Fatalf("CreateDependency b to c: %v", err)
	}

	_, err = f.service.CreateDependency(ctx, f.workspaceID, tasks.DependencyInput{PredecessorID: c.ID, SuccessorID: a.ID})
	wantKind(t, "loop", err, tasks.KindInvalid)

	err = f.service.DeleteDependency(ctx, f.workspaceID, dependency.ID)
	if err != nil {
		t.Fatalf("DeleteDependency: %v", err)
	}

	wantKind(t, "delete twice", f.service.DeleteDependency(ctx, f.workspaceID, dependency.ID), tasks.KindNotFound)
}

// TestTags checks creating tags, that names are unique without regard to case, and that deleting a
// tag removes it from tasks.
func TestTags(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	tag, err := f.service.CreateTag(ctx, f.workspaceID, "Home")
	if err != nil {
		t.Fatalf("CreateTag: %v", err)
	}

	_, err = f.service.CreateTag(ctx, f.workspaceID, "home")
	wantKind(t, "duplicate", err, tasks.KindConflict)

	_, err = f.service.CreateTag(ctx, f.workspaceID, " ")
	wantKind(t, "empty", err, tasks.KindInvalid)

	in := f.input("tagged")
	in.TagIDs = []uuid.UUID{tag.ID}
	task := f.mustCreate(t, in)

	if len(task.TagIDs) != 1 {
		t.Fatalf("tags on the task = %v, want one", task.TagIDs)
	}

	err = f.service.DeleteTag(ctx, f.workspaceID, tag.ID)
	if err != nil {
		t.Fatalf("DeleteTag: %v", err)
	}

	got, err := f.service.GetTask(ctx, f.workspaceID, task.ID)
	if err != nil || len(got.TagIDs) != 0 {
		t.Fatalf("task after the tag is deleted = %+v, %v, want no tags", got, err)
	}

	wantKind(t, "delete twice", f.service.DeleteTag(ctx, f.workspaceID, tag.ID), tasks.KindNotFound)
}

// TestUpdateTag checks renaming a tag and setting its color, that a color is kept in lower case
// and can be cleared, and the refusals for a clash, a bad color and a missing tag.
func TestUpdateTag(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	tag, err := f.service.CreateTag(ctx, f.workspaceID, "Home")
	if err != nil {
		t.Fatalf("CreateTag: %v", err)
	}

	other, err := f.service.CreateTag(ctx, f.workspaceID, "Work")
	if err != nil {
		t.Fatalf("CreateTag: %v", err)
	}

	updated, err := f.service.UpdateTag(ctx, f.workspaceID, tag.ID, "House", "#D4501A")
	if err != nil || updated.Name != "House" || updated.Color != "#d4501a" {
		t.Fatalf("UpdateTag = %+v, %v, want House in #d4501a", updated, err)
	}

	list, err := f.service.ListTags(ctx, f.workspaceID)
	if err != nil {
		t.Fatalf("ListTags: %v", err)
	}

	for _, listed := range list {
		if listed.ID == tag.ID && listed.Color != "#d4501a" {
			t.Errorf("listed color = %q, want #d4501a", listed.Color)
		}
	}

	cleared, err := f.service.UpdateTag(ctx, f.workspaceID, tag.ID, "House", "")
	if err != nil || cleared.Color != "" {
		t.Fatalf("UpdateTag with no color = %+v, %v, want no color", cleared, err)
	}

	_, err = f.service.UpdateTag(ctx, f.workspaceID, tag.ID, "work", "")
	wantKind(t, "name of another tag", err, tasks.KindConflict)

	_, err = f.service.UpdateTag(ctx, f.workspaceID, tag.ID, "House", "red")
	wantKind(t, "bad color", err, tasks.KindInvalid)

	_, err = f.service.UpdateTag(ctx, f.workspaceID, other.ID, " ", "")
	wantKind(t, "empty name", err, tasks.KindInvalid)

	_, err = f.service.UpdateTag(ctx, f.workspaceID, uuid.New(), "Ghost", "")
	wantKind(t, "missing tag", err, tasks.KindNotFound)
}
