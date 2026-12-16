package projects_test

import (
	"context"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/odyssey/backend/internal/finance"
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

// countOnDeleted returns how many live rows of a table still point at a deleted project.
func (f fixture) countOnDeleted(t *testing.T, table string) int {
	t.Helper()

	var count int

	// The table is one of the constants of the callers, never user input.
	err := f.pool.QueryRow(context.Background(),
		`SELECT count(*) FROM `+table+` AS r
		INNER JOIN projects AS p ON p.id = r.project_id
		WHERE r.workspace_id = $1 AND r.deleted_at IS NULL AND p.deleted_at IS NOT NULL`,
		f.workspaceID,
	).Scan(&count)
	if err != nil {
		t.Fatalf("count the %s on deleted projects: %v", table, err)
	}

	return count
}

// TestDeleteProjectRacesLinkingATask checks that deleting a project while a task is linked to it
// ends with no live task on the deleted project: the link either lands before the delete and is
// undone by it, or finds the project gone.
func TestDeleteProjectRacesLinkingATask(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	for range 8 {
		project := f.mustCreate(t, uuid.NewString())
		task := f.mustCreateTask(t, "racing", nil)

		in := tasks.TaskInput{Title: "racing", StatusID: f.statusID, ProjectID: &project.ID}

		errs := race(
			func() error { return f.service.Delete(ctx, f.workspaceID, project.ID) },
			func() error { _, err := f.tasks.UpdateTask(ctx, f.workspaceID, task.ID, in); return err },
			func() error { _, err := f.tasks.CreateTask(ctx, f.workspaceID, in); return err },
		)

		if errs[0] != nil {
			t.Fatalf("Delete: %v", errs[0])
		}

		// A link that lost the race is refused as invalid, and never fails any other way.
		for _, err := range errs[1:] {
			if err != nil {
				wantTaskInvalid(t, err)
			}
		}

		if count := f.countOnDeleted(t, "tasks"); count != 0 {
			t.Fatalf("%d live tasks point at a deleted project", count)
		}
	}
}

// TestDeleteProjectRacesLinkingATransaction is the same race for transactions, whose writers do
// not hold the workspace lock.
func TestDeleteProjectRacesLinkingATransaction(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	for range 8 {
		project := f.mustCreate(t, uuid.NewString())
		existing := f.mustCreateTransaction(t, nil)
		linked := f.mustCreateTransaction(t, &project.ID)

		in := finance.TransactionInput{
			Kind: finance.Expense, AmountMinor: 100, OccurredOn: existing.OccurredOn, AccountID: f.accountID,
			ProjectID: &project.ID,
		}

		stale := existing.UpdatedAt

		errs := race(
			func() error { return f.service.Delete(ctx, f.workspaceID, project.ID) },
			func() error {
				// The expected time makes this writer lock the row, the way a client edit does.
				withExpected := in
				withExpected.ExpectedUpdatedAt = &stale
				_, err := f.finance.UpdateTransaction(ctx, f.workspaceID, existing.ID, withExpected)

				return err
			},
			func() error { _, err := f.finance.CreateTransaction(ctx, f.workspaceID, in); return err },
			func() error {
				// A writer that changes a row already in the project, and a bulk change.
				_, err := f.finance.UpdateTransaction(ctx, f.workspaceID, linked.ID, in)

				return err
			},
			func() error {
				_, err := f.finance.BulkUpdateTransactions(ctx, f.workspaceID, []uuid.UUID{existing.ID},
					finance.BulkTransactionChanges{ProjectID: &project.ID})

				return err
			},
		)

		if errs[0] != nil {
			t.Fatalf("Delete: %v", errs[0])
		}

		// A link that lost the race is refused as invalid. The writer with the expected time can
		// also find its time stale, because another writer of the race changed the row first.
		for _, err := range errs[1:] {
			if err != nil {
				wantFinanceRefused(t, err)
			}
		}

		if count := f.countOnDeleted(t, "transactions"); count != 0 {
			t.Fatalf("%d live transactions point at a deleted project", count)
		}
	}
}
