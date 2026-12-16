package finance_test

import (
	"context"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/chetansinghsajwan/odyssey/backend/internal/finance"
	"github.com/chetansinghsajwan/odyssey/backend/internal/receipts"
	"github.com/chetansinghsajwan/odyssey/backend/internal/testdb"
)

// smallPoolService returns a finance service on a pool of two connections, over the fixture's
// workspace. Code that holds one connection and asks for another starves such a pool.
func smallPoolService(t *testing.T, f fixture) *finance.Service {
	t.Helper()

	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set: run `task test-backend` to start the test database")
	}

	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}

	config.MaxConns = 2

	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(pool.Close)

	store, err := receipts.NewDiskStore(f.receiptDir)
	if err != nil {
		t.Fatal(err)
	}

	return finance.New(pool, store)
}

// TestBulkUpdateNeedsOneConnection checks that four bulk updates at once finish on a pool of two
// connections: each keeps to the connection of its database transaction.
func TestBulkUpdateNeedsOneConnection(t *testing.T) {
	f := newFixture(t)
	service := smallPoolService(t, f)
	food := f.categories["Food and drink"].ID

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	var group sync.WaitGroup

	errs := make(chan error, 4)

	for range 4 {
		var ids []uuid.UUID

		for i := range 20 {
			ids = append(ids, f.mustCreate(t, f.expense(int64(100+i), date(2026, time.December, 1))).ID)
		}

		group.Go(func() {
			_, err := service.BulkUpdateTransactions(ctx, f.workspaceID, ids, finance.BulkTransactionChanges{CategoryID: &food})
			errs <- err
		})
	}

	group.Wait()
	close(errs)

	for err := range errs {
		if err != nil {
			t.Errorf("BulkUpdateTransactions on a pool of two: %v", err)
		}
	}
}

// TestDeleteAccountRacesTransactionCreate checks that an account delete and a transaction create
// at the same moment never leave a live transaction on a deleted account.
func TestDeleteAccountRacesTransactionCreate(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	for i := range 30 {
		account := f.mustAddAccount(t, "Racing "+string(rune('A'+i)), "")
		start := make(chan struct{})

		var (
			group                  sync.WaitGroup
			deleteErr, createError error
		)

		group.Go(func() {
			<-start

			deleteErr = f.service.DeleteAccount(ctx, f.workspaceID, account.ID)
		})

		group.Go(func() {
			<-start

			in := f.expense(100, date(2026, time.December, 1))
			in.AccountID = account.ID
			_, createError = f.service.CreateTransaction(ctx, f.workspaceID, in)
		})

		close(start)
		group.Wait()

		list, err := f.service.ListTransactions(ctx, f.workspaceID, everything(finance.TransactionFilter{AccountID: &account.ID}))
		if err != nil {
			t.Fatal(err)
		}

		accounts, err := f.service.ListAccounts(ctx, f.workspaceID)
		if err != nil {
			t.Fatal(err)
		}

		live := false

		for _, a := range accounts {
			live = live || a.ID == account.ID
		}

		switch {
		case !live && len(list) > 0:
			t.Fatalf("round %d: the account is deleted but %d live transactions use it", i, len(list))
		case live && deleteErr == nil, !live && deleteErr != nil:
			t.Fatalf("round %d: delete error %v but the account live = %v", i, deleteErr, live)
		case len(list) == 0 && createError == nil, len(list) > 0 && createError != nil:
			t.Fatalf("round %d: create error %v but %d transactions exist", i, createError, len(list))
		}

		if deleteErr != nil {
			wantKind(t, "delete lost the race", deleteErr, finance.KindConflict)
		}

		if createError != nil {
			wantKind(t, "create lost the race", createError, finance.KindInvalid)
		}
	}
}

// TestUpdateTransactionExpectedUpdatedAt checks the lost-update guard: a stale expected time is a
// conflict that changes nothing, the current one passes, and none keeps the old behavior.
func TestUpdateTransactionExpectedUpdatedAt(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	created := f.mustCreate(t, f.expense(100, date(2026, time.December, 1)))

	edit := f.expense(200, date(2026, time.December, 1))
	edit.ExpectedUpdatedAt = &created.UpdatedAt

	first, err := f.service.UpdateTransaction(ctx, f.workspaceID, created.ID, edit)
	if err != nil || first.AmountMinor != 200 {
		t.Fatalf("update with the current time = %+v, %v, want 200", first, err)
	}

	// The same stale time again: someone else (the first update) got in between.
	edit.AmountMinor = 300

	_, err = f.service.UpdateTransaction(ctx, f.workspaceID, created.ID, edit)
	wantKind(t, "stale update", err, finance.KindConflict)

	if got := f.mustGet(t, created.ID); got.AmountMinor != 200 {
		t.Errorf("amount = %d after a refused update, want 200", got.AmountMinor)
	}

	// A time with sub-microsecond noise still matches, as the database keeps microseconds.
	noisy := first.UpdatedAt.Add(400 * time.Nanosecond)
	edit.ExpectedUpdatedAt = &noisy

	_, err = f.service.UpdateTransaction(ctx, f.workspaceID, created.ID, edit)
	if err != nil {
		t.Errorf("update with a time off by 400ns: %v, want it accepted", err)
	}

	edit.ExpectedUpdatedAt, edit.AmountMinor = nil, 400

	_, err = f.service.UpdateTransaction(ctx, f.workspaceID, created.ID, edit)
	if err != nil {
		t.Errorf("update without an expected time: %v", err)
	}

	edit.ExpectedUpdatedAt = &created.UpdatedAt

	_, err = f.service.UpdateTransaction(ctx, f.workspaceID, uuid.New(), edit)
	wantKind(t, "unknown transaction", err, finance.KindNotFound)

	// Create ignores the field.
	in := f.expense(100, date(2026, time.December, 1))
	in.ExpectedUpdatedAt = &created.UpdatedAt

	f.mustCreate(t, in)
}

// TestRecurringExpectedDueOn checks that confirming or skipping an occurrence twice is a conflict
// the second time, and changes nothing.
func TestRecurringExpectedDueOn(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	rule := *f.mustCreate(t, f.repeating(date(2027, time.January, 15), finance.Monthly)).RecurringRuleID
	due := date(2027, time.February, 15)

	_, err := f.service.ConfirmRecurringRule(ctx, f.workspaceID, rule, finance.ConfirmInput{ExpectedDueOn: &due})
	if err != nil {
		t.Fatalf("first confirm: %v", err)
	}

	_, err = f.service.ConfirmRecurringRule(ctx, f.workspaceID, rule, finance.ConfirmInput{ExpectedDueOn: &due})
	wantKind(t, "second confirm", err, finance.KindConflict)

	_, err = f.service.SkipRecurringRule(ctx, f.workspaceID, rule, &due)
	wantKind(t, "skip of a confirmed occurrence", err, finance.KindConflict)

	list, err := f.service.ListTransactions(ctx, f.workspaceID, everything(finance.TransactionFilter{}))
	if err != nil || len(list) != 2 {
		t.Errorf("transactions = %d, %v, want the original and one confirmed", len(list), err)
	}

	rules, err := f.service.ListRecurringRules(ctx, f.workspaceID)
	if err != nil || len(rules) != 1 || !rules[0].NextDueOn.Equal(date(2027, time.March, 15)) {
		t.Fatalf("rules = %+v, %v, want next due 15 March", rules, err)
	}

	// A time of day on the expected date does not matter, and the current date is accepted.
	next := date(2027, time.March, 15).Add(13 * time.Hour)

	skipped, err := f.service.SkipRecurringRule(ctx, f.workspaceID, rule, &next)
	if err != nil || !skipped.NextDueOn.Equal(date(2027, time.April, 15)) {
		t.Fatalf("skip = %+v, %v, want due 15 April", skipped, err)
	}

	_, err = f.service.SkipRecurringRule(ctx, f.workspaceID, rule, &next)
	wantKind(t, "second skip", err, finance.KindConflict)
}

// TestConcurrentConfirmIsIdempotent checks that two confirms of one occurrence at once make one
// transaction.
func TestConcurrentConfirmIsIdempotent(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	rule := *f.mustCreate(t, f.repeating(date(2027, time.January, 15), finance.Monthly)).RecurringRuleID
	due := date(2027, time.February, 15)

	var group sync.WaitGroup

	errs := make(chan error, 2)

	for range 2 {
		group.Go(func() {
			_, err := f.service.ConfirmRecurringRule(ctx, f.workspaceID, rule, finance.ConfirmInput{ExpectedDueOn: &due})
			errs <- err
		})
	}

	group.Wait()
	close(errs)

	var succeeded, conflicted int

	for err := range errs {
		var financeErr *finance.Error

		switch {
		case err == nil:
			succeeded++
		case errors.As(err, &financeErr) && financeErr.Kind == finance.KindConflict:
			conflicted++
		default:
			t.Errorf("confirm: %v", err)
		}
	}

	if succeeded != 1 || conflicted != 1 {
		t.Errorf("%d confirms succeeded and %d conflicted, want 1 and 1", succeeded, conflicted)
	}
}

// TestAmountLimit checks that an amount at the limit is accepted and one above it is refused, for
// a transaction, a recurring rule and a budget, and that a report sums rows at the limit.
func TestAmountLimit(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	const limit = int64(10_000_000_000_000)

	for range 3 {
		f.mustCreate(t, f.expense(limit, date(2026, time.December, 1)))
	}

	_, err := f.service.CreateTransaction(ctx, f.workspaceID, f.expense(limit+1, date(2026, time.December, 1)))
	wantKind(t, "transaction above the limit", err, finance.KindInvalid)

	repeating := f.expense(limit+1, date(2026, time.December, 1))
	repeating.Repeat = finance.Monthly

	_, err = f.service.CreateTransaction(ctx, f.workspaceID, repeating)
	wantKind(t, "rule above the limit", err, finance.KindInvalid)

	food := f.categories["Food and drink"].ID

	_, err = f.service.PutBudget(ctx, f.workspaceID, food, finance.BudgetInput{AmountMinor: limit})
	if err != nil {
		t.Errorf("budget at the limit: %v", err)
	}

	_, err = f.service.PutBudget(ctx, f.workspaceID, food, finance.BudgetInput{AmountMinor: limit + 1})
	wantKind(t, "budget above the limit", err, finance.KindInvalid)

	report, err := f.service.GetReport(ctx, f.workspaceID, finance.ReportQuery{
		From: date(2026, time.December, 1), To: date(2026, time.December, 1), Granularity: finance.ByDay,
	})
	if err != nil || len(report.Buckets) != 1 || report.Buckets[0].ExpenseMinor != 3*limit {
		t.Errorf("report = %+v, %v, want one bucket with an expense of %d", report, err, 3*limit)
	}
}

// TestTextAndListLimits checks the length limits on text and the tag list, in code as in the API.
func TestTextAndListLimits(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	atLimit := f.expense(100, date(2026, time.December, 1))
	atLimit.Payee, atLimit.Note = strings.Repeat("p", 200), strings.Repeat("n", 5000)
	f.mustCreate(t, atLimit)

	// The limit counts characters, not bytes.
	multibyte := f.expense(100, date(2026, time.December, 1))
	multibyte.Payee = strings.Repeat("₹", 200)
	f.mustCreate(t, multibyte)

	tooLongPayee := f.expense(100, date(2026, time.December, 1))
	tooLongPayee.Payee = strings.Repeat("p", 201)

	tooLongNote := f.expense(100, date(2026, time.December, 1))
	tooLongNote.Note = strings.Repeat("n", 5001)

	tags := make([]uuid.UUID, 51)
	for i := range tags {
		tags[i] = uuid.New()
	}

	tooManyTags := f.expense(100, date(2026, time.December, 1))
	tooManyTags.TagIDs = tags

	for name, in := range map[string]finance.TransactionInput{"payee": tooLongPayee, "note": tooLongNote, "tags": tooManyTags} {
		_, err := f.service.CreateTransaction(ctx, f.workspaceID, in)
		wantKind(t, "create with "+name, err, finance.KindInvalid)

		existing := f.mustCreate(t, f.expense(100, date(2026, time.December, 1)))
		_, err = f.service.UpdateTransaction(ctx, f.workspaceID, existing.ID, in)
		wantKind(t, "update with "+name, err, finance.KindInvalid)
	}

	name := strings.Repeat("x", 100)

	account, err := f.service.CreateAccount(ctx, f.workspaceID, finance.AccountInput{Name: name, Kind: finance.AccountBank})
	if err != nil {
		t.Fatalf("account name at the limit: %v", err)
	}

	_, err = f.service.UpdateAccount(ctx, f.workspaceID, account.ID, finance.AccountInput{Name: name + "x", Kind: finance.AccountBank})
	wantKind(t, "update account name", err, finance.KindInvalid)

	_, err = f.service.CreateAccount(ctx, f.workspaceID, finance.AccountInput{Name: name + "y", Kind: finance.AccountBank})
	wantKind(t, "create account name", err, finance.KindInvalid)

	_, err = f.service.CreateCategory(ctx, f.workspaceID, finance.CategoryInput{Name: name, ColorIndex: 1})
	if err != nil {
		t.Fatalf("category name at the limit: %v", err)
	}

	_, err = f.service.CreateCategory(ctx, f.workspaceID, finance.CategoryInput{Name: name + "z", ColorIndex: 1})
	wantKind(t, "create category name", err, finance.KindInvalid)

	_, err = f.service.UpdateCategory(ctx, f.workspaceID, f.categories["Housing"].ID, finance.CategoryInput{Name: name + "z", ColorIndex: 1})
	wantKind(t, "update category name", err, finance.KindInvalid)
}

// TestListTransactionsRangeAndCap checks that the list needs a date range, and returns at most
// 5000 transactions, the newest first.
func TestListTransactionsRangeAndCap(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	_, err := f.service.ListTransactions(ctx, f.workspaceID, finance.TransactionFilter{})
	wantKind(t, "no range", err, finance.KindInvalid)

	_, err = f.service.ListTransactions(ctx, f.workspaceID, finance.TransactionFilter{From: date(2026, time.December, 2), To: date(2026, time.December, 1)})
	wantKind(t, "backwards range", err, finance.KindInvalid)

	pool := testdb.Open(t)

	_, err = pool.Exec(ctx,
		`INSERT INTO transactions (workspace_id, kind, amount_minor, occurred_on, account_id)
		SELECT $1, 'expense', 100, DATE '2026-01-01' + (n % 300), $2 FROM generate_series(1, 5001) AS n`,
		f.workspaceID, f.cash.ID,
	)
	if err != nil {
		t.Fatal(err)
	}

	list, err := f.service.ListTransactions(ctx, f.workspaceID, everything(finance.TransactionFilter{}))
	if err != nil || len(list) != 5000 {
		t.Fatalf("list = %d rows, %v, want 5000", len(list), err)
	}

	if !list[0].OccurredOn.After(list[4999].OccurredOn) && !list[0].OccurredOn.Equal(list[4999].OccurredOn) {
		t.Errorf("list is not newest first: %s then %s", list[0].OccurredOn, list[4999].OccurredOn)
	}
}
