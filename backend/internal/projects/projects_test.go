package projects_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/chetansinghsajwan/odyssey/backend/internal/accounts"
	"github.com/chetansinghsajwan/odyssey/backend/internal/finance"
	"github.com/chetansinghsajwan/odyssey/backend/internal/projects"
	"github.com/chetansinghsajwan/odyssey/backend/internal/receipts"
	"github.com/chetansinghsajwan/odyssey/backend/internal/tasks"
	"github.com/chetansinghsajwan/odyssey/backend/internal/testdb"
	"github.com/chetansinghsajwan/odyssey/backend/internal/workspaces"
)

// fixture is a user with a personal workspace, and the services that work on it.
type fixture struct {
	// pool is the test database, for the setup and the reads that have no service method.
	pool *pgxpool.Pool

	// service is the project service under test.
	service *projects.Service

	// tasks is the task service, which links tasks to projects.
	tasks *tasks.Service

	// finance is the finance service, which links transactions to projects.
	finance *finance.Service

	// workspaceID is the user's personal workspace.
	workspaceID uuid.UUID

	// userID is the user.
	userID uuid.UUID

	// statusID is the preset To do status.
	statusID uuid.UUID

	// accountID is the preset Cash account.
	accountID uuid.UUID
}

// newFixture signs up a fresh user and returns their workspace.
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

	store, err := receipts.NewDiskStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewDiskStore: %v", err)
	}

	f := fixture{
		pool:        pool,
		service:     projects.New(pool),
		tasks:       tasks.New(pool),
		finance:     finance.New(pool, store),
		workspaceID: list[0].ID,
		userID:      user.ID,
	}

	statuses, err := f.tasks.ListStatuses(ctx, f.workspaceID)
	if err != nil {
		t.Fatalf("ListStatuses: %v", err)
	}

	for _, status := range statuses {
		if status.Name == "To do" {
			f.statusID = status.ID
		}
	}

	accountList, err := f.finance.ListAccounts(ctx, f.workspaceID)
	if err != nil || len(accountList) != 1 {
		t.Fatalf("ListAccounts = %v, %v, want the Cash account", accountList, err)
	}

	f.accountID = accountList[0].ID

	return f
}

// mustCreate creates a project and fails the test if it cannot.
func (f fixture) mustCreate(t *testing.T, name string) projects.Project {
	t.Helper()

	project, err := f.service.Create(context.Background(), f.workspaceID, projects.ProjectInput{Name: name})
	if err != nil {
		t.Fatalf("Create(%q): %v", name, err)
	}

	return project
}

// mustCreateTask creates a task in the project and fails the test if it cannot.
func (f fixture) mustCreateTask(t *testing.T, title string, projectID *uuid.UUID) tasks.Task {
	t.Helper()

	task, err := f.tasks.CreateTask(context.Background(), f.workspaceID,
		tasks.TaskInput{Title: title, StatusID: f.statusID, ProjectID: projectID})
	if err != nil {
		t.Fatalf("CreateTask(%q): %v", title, err)
	}

	return task
}

// mustCreateTransaction creates an expense in the project and fails the test if it cannot.
func (f fixture) mustCreateTransaction(t *testing.T, projectID *uuid.UUID) finance.Transaction {
	t.Helper()

	transaction, err := f.finance.CreateTransaction(context.Background(), f.workspaceID, finance.TransactionInput{
		Kind: finance.Expense, AmountMinor: 100, OccurredOn: time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC),
		AccountID: f.accountID, ProjectID: projectID,
	})
	if err != nil {
		t.Fatalf("CreateTransaction: %v", err)
	}

	return transaction
}

// mustCreateTimeEntry inserts a stopped time entry in the project, which has no service yet, and
// returns its ID.
func (f fixture) mustCreateTimeEntry(t *testing.T, projectID *uuid.UUID) uuid.UUID {
	t.Helper()

	var id uuid.UUID

	err := f.pool.QueryRow(context.Background(),
		`INSERT INTO time_entries (workspace_id, user_id, project_id, started_at, duration)
		VALUES ($1, $2, $3, now(), interval '1 hour') RETURNING id`,
		f.workspaceID, f.userID, projectID,
	).Scan(&id)
	if err != nil {
		t.Fatalf("insert a time entry: %v", err)
	}

	return id
}

// wantKind checks that an error is a projects.Error of the given kind.
func wantKind(t *testing.T, label string, err error, kind projects.Kind) {
	t.Helper()

	var projectErr *projects.Error
	if !errors.As(err, &projectErr) || projectErr.Kind != kind {
		t.Errorf("%s: err = %v, want a projects.Error of kind %d", label, err, kind)
	}
}

// date returns a date at midnight UTC.
func date(year int, month time.Month, day int) *time.Time {
	d := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)

	return &d
}

// TestCreateAndRead checks the defaults of a new project and that it comes back in the list.
func TestCreateAndRead(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	project, err := f.service.Create(ctx, f.workspaceID, projects.ProjectInput{Name: "  Website  "})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	if project.Name != "Website" || project.Description != "" || project.Status != "active" || project.ColorIndex != 1 ||
		project.StartsOn != nil || project.EndsOn != nil || project.OwnerID != nil {
		t.Errorf("project = %+v, want the defaults", project)
	}

	full, err := f.service.Create(ctx, f.workspaceID, projects.ProjectInput{
		Name: "Launch", Description: "Ship it", Status: "archived", StartsOn: date(2026, time.December, 1),
		EndsOn: date(2026, time.December, 31), OwnerID: &f.userID, ColorIndex: 6,
	})
	if err != nil {
		t.Fatalf("Create full: %v", err)
	}

	if full.Status != "archived" || full.ColorIndex != 6 || full.OwnerID == nil || *full.OwnerID != f.userID ||
		full.StartsOn == nil || !full.StartsOn.Equal(*date(2026, time.December, 1)) ||
		full.EndsOn == nil || !full.EndsOn.Equal(*date(2026, time.December, 31)) {
		t.Errorf("full = %+v", full)
	}

	// A project may start and end on one day.
	_, err = f.service.Create(ctx, f.workspaceID, projects.ProjectInput{
		Name: "One day", StartsOn: date(2026, time.December, 5), EndsOn: date(2026, time.December, 5),
	})
	if err != nil {
		t.Errorf("a one-day project: %v", err)
	}
}

// TestListOrderAndFilter checks that active projects come first, then by name, and that the status
// filter works.
func TestListOrderAndFilter(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	f.mustCreate(t, "beta")
	f.mustCreate(t, "Alpha")

	old, err := f.service.Create(ctx, f.workspaceID, projects.ProjectInput{Name: "Aardvark", Status: "archived"})
	if err != nil {
		t.Fatal(err)
	}

	names := func(status string) []string {
		list, err := f.service.List(ctx, f.workspaceID, status)
		if err != nil {
			t.Fatalf("List(%q): %v", status, err)
		}

		var got []string
		for _, project := range list {
			got = append(got, project.Name)
		}

		return got
	}

	if got := strings.Join(names(""), ","); got != "Alpha,beta,Aardvark" {
		t.Errorf("all = %s, want Alpha,beta,Aardvark", got)
	}

	if got := strings.Join(names("archived"), ","); got != "Aardvark" {
		t.Errorf("archived = %s, want Aardvark", got)
	}

	if got := strings.Join(names("active"), ","); got != "Alpha,beta" {
		t.Errorf("active = %s, want Alpha,beta", got)
	}

	_, err = f.service.List(ctx, f.workspaceID, "done")
	wantKind(t, "bad status filter", err, projects.KindInvalid)

	err = f.service.Delete(ctx, f.workspaceID, old.ID)
	if err != nil {
		t.Fatal(err)
	}

	if got := strings.Join(names(""), ","); got != "Alpha,beta" {
		t.Errorf("after the delete = %s, want Alpha,beta", got)
	}
}

// TestValidation checks every rule a project input must meet, on create and on update.
func TestValidation(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	stranger := newFixture(t)
	existing := f.mustCreate(t, "Existing")

	bad := map[string]projects.ProjectInput{
		"empty name":         {Name: "   "},
		"long name":          {Name: strings.Repeat("n", 101)},
		"long description":   {Name: "X", Description: strings.Repeat("d", 5001)},
		"unknown status":     {Name: "X", Status: "done"},
		"color too low":      {Name: "X", ColorIndex: -1},
		"color too high":     {Name: "X", ColorIndex: 7},
		"end before start":   {Name: "X", StartsOn: date(2026, time.December, 5), EndsOn: date(2026, time.December, 4)},
		"owner not a member": {Name: "X", OwnerID: &stranger.userID},
		"owner unknown":      {Name: "X", OwnerID: new(uuid.UUID)},
	}

	for label, in := range bad {
		_, err := f.service.Create(ctx, f.workspaceID, in)
		wantKind(t, "create, "+label, err, projects.KindInvalid)

		_, err = f.service.Update(ctx, f.workspaceID, existing.ID, in)
		wantKind(t, "update, "+label, err, projects.KindInvalid)
	}

	// The limits themselves are fine.
	_, err := f.service.Create(ctx, f.workspaceID, projects.ProjectInput{
		Name: strings.Repeat("n", 100), Description: strings.Repeat("d", 5000), ColorIndex: 6,
	})
	if err != nil {
		t.Errorf("a project at the limits: %v", err)
	}

	// Nothing was changed by the refused updates.
	list, err := f.service.List(ctx, f.workspaceID, "")
	if err != nil || len(list) != 2 {
		t.Fatalf("List = %v, %v, want two projects", list, err)
	}
}

// TestDuplicateNames checks that a name is unique among a workspace's live projects without
// regard to case, that another workspace may reuse it, and that a deleted project frees it.
func TestDuplicateNames(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	first := f.mustCreate(t, "Website")
	second := f.mustCreate(t, "Mobile")

	_, err := f.service.Create(ctx, f.workspaceID, projects.ProjectInput{Name: "WEBSITE"})
	wantKind(t, "duplicate create", err, projects.KindConflict)

	_, err = f.service.Update(ctx, f.workspaceID, second.ID, projects.ProjectInput{Name: " website "})
	wantKind(t, "duplicate update", err, projects.KindConflict)

	// A project keeps its own name when it is updated.
	_, err = f.service.Update(ctx, f.workspaceID, first.ID, projects.ProjectInput{Name: "WEBSITE", Description: "same project"})
	if err != nil {
		t.Errorf("update under the same name: %v", err)
	}

	other := newFixture(t)
	other.mustCreate(t, "Website")

	err = f.service.Delete(ctx, f.workspaceID, first.ID)
	if err != nil {
		t.Fatal(err)
	}

	f.mustCreate(t, "Website")
}

// TestUpdate checks the replace semantics and the stale-edit conflict.
func TestUpdate(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	project := f.mustCreate(t, "Website")

	in := projects.ProjectInput{
		Name: "Website 2", Description: "new", Status: "archived", StartsOn: date(2026, time.January, 1),
		EndsOn: date(2026, time.February, 1), OwnerID: &f.userID, ColorIndex: 4,
		ExpectedUpdatedAt: &project.UpdatedAt,
	}

	updated, err := f.service.Update(ctx, f.workspaceID, project.ID, in)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}

	if updated.Name != "Website 2" || updated.Status != "archived" || updated.ColorIndex != 4 || updated.OwnerID == nil ||
		!updated.UpdatedAt.After(project.UpdatedAt) {
		t.Errorf("updated = %+v", updated)
	}

	// The same expected time is now stale.
	in.Name = "Website 3"

	_, err = f.service.Update(ctx, f.workspaceID, project.ID, in)
	wantKind(t, "stale update", err, projects.KindConflict)

	got, err := f.service.List(ctx, f.workspaceID, "")
	if err != nil || len(got) != 1 || got[0].Name != "Website 2" {
		t.Errorf("after the stale update = %+v, %v, want the name unchanged", got, err)
	}

	// The current time passes, and no expected time skips the check. A replace clears what it leaves out.
	in.ExpectedUpdatedAt = &updated.UpdatedAt

	again, err := f.service.Update(ctx, f.workspaceID, project.ID, in)
	if err != nil || again.Name != "Website 3" {
		t.Fatalf("Update with the current time = %+v, %v", again, err)
	}

	cleared, err := f.service.Update(ctx, f.workspaceID, project.ID, projects.ProjectInput{Name: "Website 3"})
	if err != nil || cleared.Status != "active" || cleared.OwnerID != nil || cleared.StartsOn != nil || cleared.ColorIndex != 1 || cleared.Description != "" {
		t.Errorf("replace = %+v, %v, want the left-out fields cleared", cleared, err)
	}

	_, err = f.service.Update(ctx, f.workspaceID, uuid.New(), projects.ProjectInput{Name: "Ghost"})
	wantKind(t, "update unknown", err, projects.KindNotFound)
}

// TestWorkspaceIsolation checks that one workspace cannot read, change or delete another's
// projects, and cannot link its rows to them.
func TestWorkspaceIsolation(t *testing.T) {
	mine, theirs := newFixture(t), newFixture(t)
	ctx := context.Background()

	secret := theirs.mustCreate(t, "Secret")

	list, err := mine.service.List(ctx, mine.workspaceID, "")
	if err != nil || len(list) != 0 {
		t.Errorf("List = %v, %v, want none of the other workspace's projects", list, err)
	}

	_, err = mine.service.Update(ctx, mine.workspaceID, secret.ID, projects.ProjectInput{Name: "Mine now"})
	wantKind(t, "update", err, projects.KindNotFound)

	err = mine.service.Delete(ctx, mine.workspaceID, secret.ID)
	wantKind(t, "delete", err, projects.KindNotFound)

	_, err = mine.tasks.CreateTask(ctx, mine.workspaceID, tasks.TaskInput{Title: "t", StatusID: mine.statusID, ProjectID: &secret.ID})
	if err == nil {
		t.Error("a task was linked to another workspace's project")
	}

	// The database says the same if the code is bypassed.
	task := mine.mustCreateTask(t, "mine", nil)

	_, err = mine.pool.Exec(ctx, `UPDATE tasks SET project_id = $2 WHERE id = $1`, task.ID, secret.ID)
	if err == nil {
		t.Error("the database let a task use another workspace's project")
	}

	err = mine.service.Delete(ctx, mine.workspaceID, uuid.New())
	wantKind(t, "delete unknown", err, projects.KindNotFound)

	still, err := theirs.service.List(ctx, theirs.workspaceID, "")
	if err != nil || len(still) != 1 || still[0].Name != "Secret" {
		t.Errorf("the other workspace's projects = %+v, %v, want Secret untouched", still, err)
	}
}

// TestDeleteUnlinks checks that deleting a project keeps its tasks, transactions and time entries
// and removes the project from them, and leaves the rows of other projects alone.
func TestDeleteUnlinks(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	doomed, kept := f.mustCreate(t, "Doomed"), f.mustCreate(t, "Kept")

	task := f.mustCreateTask(t, "in the doomed one", &doomed.ID)
	keptTask := f.mustCreateTask(t, "in the kept one", &kept.ID)
	transaction := f.mustCreateTransaction(t, &doomed.ID)
	keptTransaction := f.mustCreateTransaction(t, &kept.ID)
	entry, keptEntry := f.mustCreateTimeEntry(t, &doomed.ID), f.mustCreateTimeEntry(t, &kept.ID)

	err := f.service.Delete(ctx, f.workspaceID, doomed.ID)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}

	got, err := f.tasks.GetTask(ctx, f.workspaceID, task.ID)
	if err != nil || got.ProjectID != nil || !got.UpdatedAt.After(task.UpdatedAt) {
		t.Errorf("task = %+v, %v, want it kept with no project and a newer updatedAt", got, err)
	}

	gotKept, err := f.tasks.GetTask(ctx, f.workspaceID, keptTask.ID)
	if err != nil || gotKept.ProjectID == nil || *gotKept.ProjectID != kept.ID {
		t.Errorf("the other task = %+v, %v, want it left in its project", gotKept, err)
	}

	gotTransaction, err := f.finance.GetTransaction(ctx, f.workspaceID, transaction.ID)
	if err != nil || gotTransaction.ProjectID != nil {
		t.Errorf("transaction = %+v, %v, want it kept with no project", gotTransaction, err)
	}

	gotKeptTransaction, err := f.finance.GetTransaction(ctx, f.workspaceID, keptTransaction.ID)
	if err != nil || gotKeptTransaction.ProjectID == nil {
		t.Errorf("the other transaction = %+v, %v, want it left in its project", gotKeptTransaction, err)
	}

	for id, wantLinked := range map[uuid.UUID]bool{entry: false, keptEntry: true} {
		var linked bool

		err = f.pool.QueryRow(ctx, `SELECT project_id IS NOT NULL FROM time_entries WHERE id = $1 AND deleted_at IS NULL`, id).Scan(&linked)
		if err != nil || linked != wantLinked {
			t.Errorf("time entry %s linked = %v, %v, want %v", id, linked, err, wantLinked)
		}
	}

	err = f.service.Delete(ctx, f.workspaceID, doomed.ID)
	wantKind(t, "delete twice", err, projects.KindNotFound)

	// A deleted project cannot be linked to.
	_, err = f.tasks.CreateTask(ctx, f.workspaceID, tasks.TaskInput{Title: "late", StatusID: f.statusID, ProjectID: &doomed.ID})
	if err == nil {
		t.Error("a task was linked to a deleted project")
	}
}

// wantTaskInvalid checks that an error is a tasks.Error for a request that broke a rule.
func wantTaskInvalid(t *testing.T, err error) {
	t.Helper()

	var taskErr *tasks.Error
	if !errors.As(err, &taskErr) || taskErr.Kind != tasks.KindInvalid {
		t.Errorf("err = %v, want a tasks.Error of kind invalid", err)
	}
}

// wantFinanceRefused checks that an error is a finance.Error for a request that was refused: it
// broke a rule, or its expected time was stale because a writer of the race changed the row first.
func wantFinanceRefused(t *testing.T, err error) {
	t.Helper()

	var financeErr *finance.Error
	if !errors.As(err, &financeErr) || (financeErr.Kind != finance.KindInvalid && financeErr.Kind != finance.KindConflict) {
		t.Errorf("err = %v, want a finance.Error of kind invalid or conflict", err)
	}
}

// TestNesting checks putting a project inside another, the refusals for a loop, an unknown parent
// and a parent of another workspace, and that deleting a parent moves its sub-projects up.
func TestNesting(t *testing.T) {
	f := newFixture(t)
	other := newFixture(t)
	ctx := context.Background()

	root := f.mustCreate(t, "Root")

	child, err := f.service.Create(ctx, f.workspaceID, projects.ProjectInput{Name: "Child", ParentID: &root.ID})
	if err != nil || child.ParentID == nil || *child.ParentID != root.ID {
		t.Fatalf("Create under a parent = %+v, %v, want Root as the parent", child, err)
	}

	grandchild, err := f.service.Create(ctx, f.workspaceID, projects.ProjectInput{Name: "Grandchild", ParentID: &child.ID})
	if err != nil {
		t.Fatalf("Create a grandchild: %v", err)
	}

	_, err = f.service.Update(ctx, f.workspaceID, root.ID, projects.ProjectInput{Name: "Root", ParentID: &root.ID})
	wantKind(t, "its own parent", err, projects.KindInvalid)

	_, err = f.service.Update(ctx, f.workspaceID, root.ID, projects.ProjectInput{Name: "Root", ParentID: &grandchild.ID})
	wantKind(t, "a loop", err, projects.KindInvalid)

	unknown := uuid.New()

	_, err = f.service.Create(ctx, f.workspaceID, projects.ProjectInput{Name: "Orphan", ParentID: &unknown})
	wantKind(t, "unknown parent", err, projects.KindInvalid)

	foreign := other.mustCreate(t, "Foreign")

	_, err = f.service.Create(ctx, f.workspaceID, projects.ProjectInput{Name: "Stray", ParentID: &foreign.ID})
	wantKind(t, "parent of another workspace", err, projects.KindInvalid)

	err = f.service.Delete(ctx, f.workspaceID, child.ID)
	if err != nil {
		t.Fatalf("Delete the middle project: %v", err)
	}

	list, err := f.service.List(ctx, f.workspaceID, "")
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	for _, project := range list {
		if project.ID == grandchild.ID && (project.ParentID == nil || *project.ParentID != root.ID) {
			t.Errorf("grandchild parent = %v, want it moved up to Root", project.ParentID)
		}
	}
}
