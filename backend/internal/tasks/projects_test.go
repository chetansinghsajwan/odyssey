package tasks_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/odyssey/backend/internal/projects"
	"github.com/chetansinghsajwan/odyssey/backend/internal/tasks"
)

// mustProject creates a project in the fixture's workspace and fails the test if it cannot.
func (f fixture) mustProject(t *testing.T, name, status string) projects.Project {
	t.Helper()

	project, err := f.projects.Create(context.Background(), f.workspaceID, projects.ProjectInput{Name: name, Status: status})
	if err != nil {
		t.Fatalf("Create project %q: %v", name, err)
	}

	return project
}

// wantProject checks that a task is in the project, or in none when the ID is nil.
func wantProject(t *testing.T, label string, task tasks.Task, want *uuid.UUID) {
	t.Helper()

	if (task.ProjectID == nil) != (want == nil) || (want != nil && *task.ProjectID != *want) {
		t.Errorf("%s: project = %v, want %v", label, task.ProjectID, want)
	}
}

// TestTaskProject checks linking a task to a project on create and update, and that an archived
// project passes while an unknown, foreign or deleted one is refused.
func TestTaskProject(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	first, archived := f.mustProject(t, "First", ""), f.mustProject(t, "Old", "archived")

	in := f.input("linked")
	in.ProjectID = &first.ID

	task := f.mustCreate(t, in)
	wantProject(t, "created", task, &first.ID)
	wantProject(t, "read", f.mustGet(t, task.ID), &first.ID)

	list, err := f.service.ListTasks(ctx, f.workspaceID)
	if err != nil || len(list) != 1 {
		t.Fatalf("ListTasks = %v, %v", list, err)
	}

	wantProject(t, "listed", list[0], &first.ID)

	in.ProjectID = &archived.ID

	moved, err := f.service.UpdateTask(ctx, f.workspaceID, task.ID, in)
	if err != nil {
		t.Fatalf("UpdateTask into an archived project: %v", err)
	}

	wantProject(t, "moved to the archived project", moved, &archived.ID)

	// The task is replaced as a whole, so a task with no project is a task removed from its project.
	cleared, err := f.service.UpdateTask(ctx, f.workspaceID, task.ID, f.input("linked"))
	if err != nil {
		t.Fatalf("UpdateTask without a project: %v", err)
	}

	wantProject(t, "cleared", cleared, nil)

	// An unknown project, one of another workspace and a deleted one are all refused, on create and
	// on update, with a message and a 400.
	other := newFixture(t)
	foreign := other.mustProject(t, "Theirs", "")
	gone := f.mustProject(t, "Gone", "")

	err = f.projects.Delete(ctx, f.workspaceID, gone.ID)
	if err != nil {
		t.Fatal(err)
	}

	for label, id := range map[string]uuid.UUID{"unknown": uuid.New(), "foreign": foreign.ID, "deleted": gone.ID} {
		bad := f.input("bad")
		bad.ProjectID = &id

		_, err = f.service.CreateTask(ctx, f.workspaceID, bad)
		wantKind(t, label+", create", err, tasks.KindInvalid)
		wantMessage(t, label+", create", err, "project")

		_, err = f.service.UpdateTask(ctx, f.workspaceID, task.ID, bad)
		wantKind(t, label+", update", err, tasks.KindInvalid)
	}

	wantProject(t, "after the refused updates", f.mustGet(t, task.ID), nil)
}

// TestBulkTaskProject checks that a bulk change sets or clears the project of every task, all or
// nothing, and that the two cannot be combined.
func TestBulkTaskProject(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	project := f.mustProject(t, "Bulk", "")
	other := newFixture(t)
	foreign := other.mustProject(t, "Theirs", "")

	a, b, c := f.mustCreate(t, f.input("a")), f.mustCreate(t, f.input("b")), f.mustCreate(t, f.input("c"))
	ids := taskIDs(a, b, c)

	updated, err := f.service.BulkUpdateTasks(ctx, f.workspaceID, ids, tasks.BulkTaskChanges{ProjectID: &project.ID})
	if err != nil || len(updated) != 3 {
		t.Fatalf("BulkUpdateTasks = %v, %v", updated, err)
	}

	for i, task := range updated {
		wantProject(t, "set "+task.Title, task, &project.ID)

		if task.ID != ids[i] {
			t.Errorf("result %d is %s, want the order of the IDs", i, task.ID)
		}
	}

	// A project of another workspace or an unknown task changes nothing.
	_, err = f.service.BulkUpdateTasks(ctx, f.workspaceID, ids, tasks.BulkTaskChanges{ClearProject: true, ProjectID: &foreign.ID})
	wantKind(t, "set and clear", err, tasks.KindInvalid)

	_, err = f.service.BulkUpdateTasks(ctx, f.workspaceID, ids, tasks.BulkTaskChanges{ProjectID: &foreign.ID})
	wantKind(t, "foreign project", err, tasks.KindInvalid)

	_, err = f.service.BulkUpdateTasks(ctx, f.workspaceID, append(taskIDs(a), uuid.New()), tasks.BulkTaskChanges{ClearProject: true})
	wantKind(t, "unknown task", err, tasks.KindNotFound)

	for _, task := range []tasks.Task{a, b, c} {
		wantProject(t, "after the refused changes, "+task.Title, f.mustGet(t, task.ID), &project.ID)
	}

	cleared, err := f.service.BulkUpdateTasks(ctx, f.workspaceID, taskIDs(a, b), tasks.BulkTaskChanges{ClearProject: true})
	if err != nil || len(cleared) != 2 {
		t.Fatalf("clear = %v, %v", cleared, err)
	}

	wantProject(t, "cleared a", f.mustGet(t, a.ID), nil)
	wantProject(t, "cleared b", f.mustGet(t, b.ID), nil)
	wantProject(t, "c is kept", f.mustGet(t, c.ID), &project.ID)

	// A project change counts as a change, so it needs no other field.
	_, err = f.service.BulkUpdateTasks(ctx, f.workspaceID, taskIDs(a), tasks.BulkTaskChanges{})
	wantKind(t, "no change", err, tasks.KindInvalid)
}
