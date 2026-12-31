package timeentries_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/odyssey/backend/internal/accounts"
	"github.com/chetansinghsajwan/odyssey/backend/internal/projects"
	"github.com/chetansinghsajwan/odyssey/backend/internal/tasks"
	"github.com/chetansinghsajwan/odyssey/backend/internal/testdb"
	"github.com/chetansinghsajwan/odyssey/backend/internal/timeentries"
	"github.com/chetansinghsajwan/odyssey/backend/internal/workspaces"
)

// fixture is a user with a personal workspace and a task, and the service on the test database.
type fixture struct {
	// service is the time entry service under test.
	service *timeentries.Service

	// workspaceID is the user's personal workspace.
	workspaceID uuid.UUID

	// userID is the user.
	userID uuid.UUID

	// otherUserID is a second user, who owns none of the user's entries.
	otherUserID uuid.UUID

	// taskID is a task in the workspace.
	taskID uuid.UUID

	// projectID is a project in the workspace.
	projectID uuid.UUID
}

// newFixture signs up two fresh users and returns the first one's workspace with a task in it.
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

	taskService := tasks.New(pool)

	statuses, err := taskService.ListStatuses(ctx, list[0].ID)
	if err != nil || len(statuses) == 0 {
		t.Fatalf("ListStatuses = %v, %v, want statuses", statuses, err)
	}

	task, err := taskService.CreateTask(ctx, list[0].ID, tasks.TaskInput{Title: "Write", StatusID: statuses[0].ID})
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}

	project, err := projects.New(pool).Create(ctx, list[0].ID, projects.ProjectInput{Name: "Launch"})
	if err != nil {
		t.Fatalf("Create project: %v", err)
	}

	return fixture{
		service: timeentries.New(pool), workspaceID: list[0].ID,
		userID: user.ID, otherUserID: other.ID, taskID: task.ID, projectID: project.ID,
	}
}

// at returns a time n days after a fixed day, so a test can place entries on known days.
func at(days int) time.Time {
	return time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC).AddDate(0, 0, days)
}

// kindOf returns the kind of a timeentries.Error, or 0 when err is not one.
func kindOf(err error) timeentries.Kind {
	var entryError *timeentries.Error
	if errors.As(err, &entryError) {
		return entryError.Kind
	}

	return 0
}

func TestCreateStoresAFinishedEntryLinkedToATask(t *testing.T) {
	f := newFixture(t)

	entry, err := f.service.Create(context.Background(), f.workspaceID, f.userID, timeentries.EntryInput{
		TaskID: &f.taskID, Description: "  draft  ", StartedAt: at(0), DurationSeconds: 5400,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	if entry.Description != "draft" || entry.IsRunning || entry.TaskID == nil || *entry.TaskID != f.taskID {
		t.Errorf("Create = %+v, want a finished entry linked to the task with a trimmed description", entry)
	}

	if entry.DurationSeconds == nil || *entry.DurationSeconds != 5400 {
		t.Errorf("DurationSeconds = %v, want 5400", entry.DurationSeconds)
	}
}

func TestCreateRejectsBadInput(t *testing.T) {
	f := newFixture(t)
	missing := uuid.New()

	cases := map[string]struct {
		in   timeentries.EntryInput
		want timeentries.Kind
	}{
		"zero duration":    {timeentries.EntryInput{StartedAt: at(0)}, timeentries.KindInvalid},
		"over a day":       {timeentries.EntryInput{StartedAt: at(0), DurationSeconds: 86401}, timeentries.KindInvalid},
		"long description": {timeentries.EntryInput{StartedAt: at(0), DurationSeconds: 60, Description: strings.Repeat("a", 501)}, timeentries.KindInvalid},
		"unknown task":     {timeentries.EntryInput{StartedAt: at(0), DurationSeconds: 60, TaskID: &missing}, timeentries.KindNotFound},
	}

	for name, c := range cases {
		_, err := f.service.Create(context.Background(), f.workspaceID, f.userID, c.in)
		if kindOf(err) != c.want {
			t.Errorf("Create(%s) error = %v, want kind %d", name, err, c.want)
		}
	}
}

func TestStartStopFillsTheDuration(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	running, err := f.service.Start(ctx, f.workspaceID, f.userID, timeentries.StartInput{Description: "focus"})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}

	if !running.IsRunning || running.DurationSeconds != nil {
		t.Fatalf("Start = %+v, want a running entry with no duration", running)
	}

	stopped, err := f.service.Stop(ctx, f.workspaceID, f.userID, running.ID)
	if err != nil {
		t.Fatalf("Stop: %v", err)
	}

	if stopped.IsRunning || stopped.DurationSeconds == nil || *stopped.DurationSeconds < 1 {
		t.Errorf("Stop = %+v, want a finished entry with a duration", stopped)
	}

	_, err = f.service.Stop(ctx, f.workspaceID, f.userID, running.ID)
	if kindOf(err) != timeentries.KindConflict {
		t.Errorf("a second Stop error = %v, want a conflict", err)
	}
}

func TestSeveralTimersRunAtOnce(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	for _, description := range []string{"one", "two"} {
		_, err := f.service.Start(ctx, f.workspaceID, f.userID, timeentries.StartInput{Description: description})
		if err != nil {
			t.Fatalf("Start %q: %v", description, err)
		}
	}

	list, err := f.service.List(ctx, f.workspaceID, f.userID, nil, nil)
	if err != nil || len(list) != 2 {
		t.Fatalf("List = %v, %v, want two entries", list, err)
	}

	for _, entry := range list {
		if !entry.IsRunning {
			t.Errorf("entry %q is stopped, want both timers running", entry.Description)
		}
	}
}

func TestPauseAndResumeKeepTheTimerRunning(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	running, err := f.service.Start(ctx, f.workspaceID, f.userID, timeentries.StartInput{Description: "focus"})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}

	paused, err := f.service.Pause(ctx, f.workspaceID, f.userID, running.ID)
	if err != nil {
		t.Fatalf("Pause: %v", err)
	}

	if !paused.IsRunning || paused.PausedAt == nil {
		t.Fatalf("Pause = %+v, want a running entry with a pause", paused)
	}

	_, err = f.service.Pause(ctx, f.workspaceID, f.userID, running.ID)
	if kindOf(err) != timeentries.KindConflict {
		t.Errorf("a second Pause error = %v, want a conflict", err)
	}

	resumed, err := f.service.Resume(ctx, f.workspaceID, f.userID, running.ID)
	if err != nil {
		t.Fatalf("Resume: %v", err)
	}

	if !resumed.IsRunning || resumed.PausedAt != nil || resumed.PausedSeconds < 0 {
		t.Fatalf("Resume = %+v, want a running entry with no pause", resumed)
	}

	_, err = f.service.Resume(ctx, f.workspaceID, f.userID, running.ID)
	if kindOf(err) != timeentries.KindConflict {
		t.Errorf("a second Resume error = %v, want a conflict", err)
	}

	_, err = f.service.Pause(ctx, f.workspaceID, f.userID, running.ID)
	if err != nil {
		t.Fatalf("Pause again: %v", err)
	}

	stopped, err := f.service.Stop(ctx, f.workspaceID, f.userID, running.ID)
	if err != nil {
		t.Fatalf("Stop a paused timer: %v", err)
	}

	if stopped.IsRunning || stopped.PausedAt != nil || stopped.PausedSeconds != 0 || stopped.DurationSeconds == nil {
		t.Errorf("Stop = %+v, want a finished entry with a duration and no pauses", stopped)
	}

	_, err = f.service.Pause(ctx, f.workspaceID, f.userID, running.ID)
	if kindOf(err) != timeentries.KindConflict {
		t.Errorf("Pause of a finished entry error = %v, want a conflict", err)
	}
}

func TestListKeepsToTheRangeButAlwaysReturnsTheRunningTimer(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	for day := range 3 {
		_, err := f.service.Create(ctx, f.workspaceID, f.userID, timeentries.EntryInput{StartedAt: at(day), DurationSeconds: 60})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
	}

	_, err := f.service.Start(ctx, f.workspaceID, f.userID, timeentries.StartInput{})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}

	from, to := at(1), at(2)

	ranged, err := f.service.List(ctx, f.workspaceID, f.userID, &from, &to)
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	if len(ranged) != 2 || !ranged[0].IsRunning || !ranged[1].StartedAt.Equal(at(1)) {
		t.Errorf("List in a range = %+v, want the running timer and the entry of day 1", ranged)
	}
}

func TestUpdateChangesAFinishedEntryButNotARunningOne(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	entry, err := f.service.Create(ctx, f.workspaceID, f.userID, timeentries.EntryInput{StartedAt: at(0), DurationSeconds: 60})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	changed, err := f.service.Update(ctx, f.workspaceID, f.userID, entry.ID, timeentries.EntryInput{
		TaskID: &f.taskID, Description: "moved", StartedAt: at(3), DurationSeconds: 120,
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}

	if changed.Description != "moved" || changed.TaskID == nil || !changed.StartedAt.Equal(at(3)) || *changed.DurationSeconds != 120 {
		t.Errorf("Update = %+v, want the new fields", changed)
	}

	running, err := f.service.Start(ctx, f.workspaceID, f.userID, timeentries.StartInput{})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}

	_, err = f.service.Update(ctx, f.workspaceID, f.userID, running.ID, timeentries.EntryInput{StartedAt: at(0), DurationSeconds: 60})
	if kindOf(err) != timeentries.KindNotFound {
		t.Errorf("Update of a running timer error = %v, want not found", err)
	}
}

func TestAnotherUserCannotSeeChangeStopOrDeleteAnEntry(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	entry, err := f.service.Create(ctx, f.workspaceID, f.userID, timeentries.EntryInput{StartedAt: at(0), DurationSeconds: 60})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	running, err := f.service.Start(ctx, f.workspaceID, f.userID, timeentries.StartInput{})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}

	list, err := f.service.List(ctx, f.workspaceID, f.otherUserID, nil, nil)
	if err != nil || len(list) != 0 {
		t.Errorf("List as another user = %v, %v, want nothing", list, err)
	}

	_, err = f.service.Update(ctx, f.workspaceID, f.otherUserID, entry.ID, timeentries.EntryInput{StartedAt: at(0), DurationSeconds: 60})
	if kindOf(err) != timeentries.KindNotFound {
		t.Errorf("Update as another user error = %v, want not found", err)
	}

	_, err = f.service.Stop(ctx, f.workspaceID, f.otherUserID, running.ID)
	if kindOf(err) != timeentries.KindConflict {
		t.Errorf("Stop as another user error = %v, want a conflict", err)
	}

	_, err = f.service.Pause(ctx, f.workspaceID, f.otherUserID, running.ID)
	if kindOf(err) != timeentries.KindConflict {
		t.Errorf("Pause as another user error = %v, want a conflict", err)
	}

	err = f.service.Delete(ctx, f.workspaceID, f.otherUserID, entry.ID)
	if kindOf(err) != timeentries.KindNotFound {
		t.Errorf("Delete as another user error = %v, want not found", err)
	}
}

func TestDeleteRemovesTheEntryAndFreesTheTimer(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	running, err := f.service.Start(ctx, f.workspaceID, f.userID, timeentries.StartInput{})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}

	err = f.service.Delete(ctx, f.workspaceID, f.userID, running.ID)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}

	list, err := f.service.List(ctx, f.workspaceID, f.userID, nil, nil)
	if err != nil || len(list) != 0 {
		t.Errorf("List after Delete = %v, %v, want nothing", list, err)
	}

	if kindOf(f.service.Delete(ctx, f.workspaceID, f.userID, running.ID)) != timeentries.KindNotFound {
		t.Error("a second Delete should be not found")
	}

	_, err = f.service.Start(ctx, f.workspaceID, f.userID, timeentries.StartInput{})
	if err != nil {
		t.Errorf("Start after deleting the timer: %v", err)
	}
}

func TestAnEntryCanBelongToAProjectAndLoseIt(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	created, err := f.service.Create(ctx, f.workspaceID, f.userID, timeentries.EntryInput{
		ProjectID: &f.projectID, StartedAt: at(0), DurationSeconds: 60,
	})
	if err != nil || created.ProjectID == nil || *created.ProjectID != f.projectID {
		t.Fatalf("Create = %+v, %v, want an entry in the project", created, err)
	}

	started, err := f.service.Start(ctx, f.workspaceID, f.userID, timeentries.StartInput{ProjectID: &f.projectID})
	if err != nil || started.ProjectID == nil || *started.ProjectID != f.projectID {
		t.Fatalf("Start = %+v, %v, want a timer in the project", started, err)
	}

	updated, err := f.service.Update(ctx, f.workspaceID, f.userID, created.ID, timeentries.EntryInput{
		StartedAt: at(0), DurationSeconds: 60,
	})
	if err != nil || updated.ProjectID != nil {
		t.Errorf("Update = %+v, %v, want the project cleared", updated, err)
	}
}

func TestAnEntryRejectsAProjectOfNoWorkspace(t *testing.T) {
	f := newFixture(t)
	missing := uuid.New()

	_, err := f.service.Create(context.Background(), f.workspaceID, f.userID, timeentries.EntryInput{
		ProjectID: &missing, StartedAt: at(0), DurationSeconds: 60,
	})
	if kindOf(err) != timeentries.KindInvalid {
		t.Errorf("Create with an unknown project: %v, want KindInvalid", err)
	}
}
