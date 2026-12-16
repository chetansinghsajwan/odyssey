package finance_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/odyssey/backend/internal/finance"
	"github.com/chetansinghsajwan/odyssey/backend/internal/projects"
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

// wantProject checks that a transaction is in the project, or in none when the ID is nil.
func wantProject(t *testing.T, label string, transaction finance.Transaction, want *uuid.UUID) {
	t.Helper()

	if (transaction.ProjectID == nil) != (want == nil) || (want != nil && *transaction.ProjectID != *want) {
		t.Errorf("%s: project = %v, want %v", label, transaction.ProjectID, want)
	}
}

// TestTransactionProject checks linking a transaction to a project on create and update, and that
// an archived project passes while an unknown, foreign or deleted one is refused.
func TestTransactionProject(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	first, archived := f.mustProject(t, "First", ""), f.mustProject(t, "Old", "archived")

	in := f.expense(100, date(2026, time.December, 1))
	in.ProjectID = &first.ID

	created := f.mustCreate(t, in)
	wantProject(t, "created", created, &first.ID)

	got, err := f.service.GetTransaction(ctx, f.workspaceID, created.ID)
	if err != nil {
		t.Fatal(err)
	}

	wantProject(t, "read", got, &first.ID)

	in.ProjectID = &archived.ID

	moved, err := f.service.UpdateTransaction(ctx, f.workspaceID, created.ID, in)
	if err != nil {
		t.Fatalf("UpdateTransaction into an archived project: %v", err)
	}

	wantProject(t, "moved", moved, &archived.ID)

	cleared, err := f.service.UpdateTransaction(ctx, f.workspaceID, created.ID, f.expense(100, date(2026, time.December, 1)))
	if err != nil {
		t.Fatal(err)
	}

	wantProject(t, "cleared", cleared, nil)

	theirs := newFixture(t)
	foreign := theirs.mustProject(t, "Theirs", "")
	gone := f.mustProject(t, "Gone", "")

	err = f.projects.Delete(ctx, f.workspaceID, gone.ID)
	if err != nil {
		t.Fatal(err)
	}

	for label, id := range map[string]uuid.UUID{"unknown": uuid.New(), "foreign": foreign.ID, "deleted": gone.ID} {
		bad := f.expense(100, date(2026, time.December, 1))
		bad.ProjectID = &id

		_, err = f.service.CreateTransaction(ctx, f.workspaceID, bad)
		wantKind(t, label+", create", err, finance.KindInvalid)

		_, err = f.service.UpdateTransaction(ctx, f.workspaceID, created.ID, bad)
		wantKind(t, label+", update", err, finance.KindInvalid)
	}

	// A transaction that repeats keeps its project on the first transaction only: the rule has none.
	repeating := f.expense(100, date(2026, time.December, 1))
	repeating.ProjectID, repeating.Repeat = &first.ID, finance.Monthly

	firstOccurrence := f.mustCreate(t, repeating)
	wantProject(t, "repeating", firstOccurrence, &first.ID)
}

// TestTransactionListByProject checks the project filter of the list, alone and with another
// filter.
func TestTransactionListByProject(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	a, b := f.mustProject(t, "A", ""), f.mustProject(t, "B", "")

	inA, inB := f.expense(100, date(2026, time.December, 1)), f.expense(200, date(2026, time.December, 2))
	inA.ProjectID, inB.ProjectID = &a.ID, &b.ID

	inA2 := f.expense(300, date(2026, time.December, 3))
	inA2.ProjectID = &a.ID

	f.mustCreate(t, inA)
	f.mustCreate(t, inB)
	f.mustCreate(t, inA2)
	f.mustCreate(t, f.expense(400, date(2026, time.December, 4)))

	amounts := func(filter finance.TransactionFilter) []int64 {
		list, err := f.service.ListTransactions(ctx, f.workspaceID, everything(filter))
		if err != nil {
			t.Fatalf("ListTransactions: %v", err)
		}

		var got []int64
		for _, transaction := range list {
			got = append(got, transaction.AmountMinor)
		}

		return got
	}

	if got := amounts(finance.TransactionFilter{ProjectID: &a.ID}); len(got) != 2 || got[0] != 300 || got[1] != 100 {
		t.Errorf("project A = %v, want [300 100]", got)
	}

	if got := amounts(finance.TransactionFilter{ProjectID: &b.ID}); len(got) != 1 || got[0] != 200 {
		t.Errorf("project B = %v, want [200]", got)
	}

	if got := amounts(finance.TransactionFilter{}); len(got) != 4 {
		t.Errorf("no project filter = %v, want all four", got)
	}

	unknown := uuid.New()
	if got := amounts(finance.TransactionFilter{ProjectID: &unknown}); len(got) != 0 {
		t.Errorf("unknown project = %v, want none", got)
	}

	only := amounts(finance.TransactionFilter{ProjectID: &a.ID, From: date(2026, time.December, 2), To: date(2026, time.December, 31)})
	if len(only) != 1 || only[0] != 300 {
		t.Errorf("project A from the 2nd = %v, want [300]", only)
	}
}

// TestBulkTransactionProject checks that a bulk change sets or clears the project of every
// transaction, all or nothing, and that the two cannot be combined.
func TestBulkTransactionProject(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	project := f.mustProject(t, "Bulk", "")
	foreign := newFixture(t).mustProject(t, "Theirs", "")

	a, b := f.mustCreate(t, f.expense(100, date(2026, time.December, 1))), f.mustCreate(t, f.expense(200, date(2026, time.December, 2)))
	ids := []uuid.UUID{a.ID, b.ID}

	updated, err := f.service.BulkUpdateTransactions(ctx, f.workspaceID, ids, finance.BulkTransactionChanges{ProjectID: &project.ID})
	if err != nil || len(updated) != 2 {
		t.Fatalf("BulkUpdateTransactions = %v, %v", updated, err)
	}

	wantProject(t, "set a", updated[0], &project.ID)
	wantProject(t, "set b", updated[1], &project.ID)

	_, err = f.service.BulkUpdateTransactions(ctx, f.workspaceID, ids, finance.BulkTransactionChanges{ProjectID: &project.ID, ClearProject: true})
	wantKind(t, "set and clear", err, finance.KindInvalid)

	_, err = f.service.BulkUpdateTransactions(ctx, f.workspaceID, ids, finance.BulkTransactionChanges{ProjectID: &foreign.ID})
	wantKind(t, "foreign project", err, finance.KindInvalid)

	_, err = f.service.BulkUpdateTransactions(ctx, f.workspaceID, []uuid.UUID{a.ID, uuid.New()}, finance.BulkTransactionChanges{ClearProject: true})
	wantKind(t, "unknown transaction", err, finance.KindNotFound)

	for _, id := range ids {
		got, err := f.service.GetTransaction(ctx, f.workspaceID, id)
		if err != nil {
			t.Fatal(err)
		}

		wantProject(t, "after the refused changes", got, &project.ID)
	}

	cleared, err := f.service.BulkUpdateTransactions(ctx, f.workspaceID, []uuid.UUID{a.ID}, finance.BulkTransactionChanges{ClearProject: true})
	if err != nil || len(cleared) != 1 {
		t.Fatalf("clear = %v, %v", cleared, err)
	}

	wantProject(t, "cleared a", cleared[0], nil)

	got, err := f.service.GetTransaction(ctx, f.workspaceID, b.ID)
	if err != nil {
		t.Fatal(err)
	}

	wantProject(t, "b is kept", got, &project.ID)
}
