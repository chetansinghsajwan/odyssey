package finance_test

import (
	"context"
	"errors"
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
	// service is the finance service under test.
	service *finance.Service

	// pool is the test database, for the setup that has no service method.
	pool *pgxpool.Pool

	// tasks is the task service, which owns the shared tags.
	tasks *tasks.Service

	// projects is the project service, which makes the projects transactions are linked to.
	projects *projects.Service

	// workspaceID is the user's personal workspace.
	workspaceID uuid.UUID

	// receiptDir is the directory the receipt store writes to.
	receiptDir string

	// cash is the preset Cash account.
	cash finance.Account

	// categories are the preset categories by name.
	categories map[string]finance.Category
}

// newFixture signs up a fresh user and returns their workspace, with its presets looked up.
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

	// Most tests count in rupees. A workspace made now starts in US dollars, so these start in
	// rupees on purpose, and the tests of the default say so themselves.
	testdb.UseCurrency(t, pool, list[0].ID, "INR")

	dir := t.TempDir()

	store, err := receipts.NewDiskStore(dir)
	if err != nil {
		t.Fatalf("NewDiskStore: %v", err)
	}

	f := fixture{
		service:     finance.New(pool, store),
		pool:        pool,
		tasks:       tasks.New(pool),
		projects:    projects.New(pool),
		workspaceID: list[0].ID,
		receiptDir:  dir,
		categories:  map[string]finance.Category{},
	}

	accountList, err := f.service.ListAccounts(ctx, f.workspaceID)
	if err != nil || len(accountList) != 1 {
		t.Fatalf("ListAccounts = %v, %v, want the Cash account", accountList, err)
	}

	f.cash = accountList[0]

	categoryList, err := f.service.ListCategories(ctx, f.workspaceID)
	if err != nil {
		t.Fatalf("ListCategories: %v", err)
	}

	for _, category := range categoryList {
		f.categories[category.Name] = category
	}

	return f
}

// date returns a date at midnight UTC.
func date(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

// expense returns the smallest valid expense input on the Cash account.
func (f fixture) expense(amountMinor int64, on time.Time) finance.TransactionInput {
	return finance.TransactionInput{Kind: finance.Expense, AmountMinor: amountMinor, OccurredOn: on, AccountID: f.cash.ID}
}

// mustCreate creates a transaction and fails the test if it cannot.
func (f fixture) mustCreate(t *testing.T, in finance.TransactionInput) finance.Transaction {
	t.Helper()

	transaction, err := f.service.CreateTransaction(context.Background(), f.workspaceID, in)
	if err != nil {
		t.Fatalf("CreateTransaction: %v", err)
	}

	return transaction
}

// mustAddAccount creates an account and fails the test if it cannot.
func (f fixture) mustAddAccount(t *testing.T, name, currencyCode string) finance.Account {
	t.Helper()

	account, err := f.service.CreateAccount(context.Background(), f.workspaceID,
		finance.AccountInput{Name: name, Kind: finance.AccountBank, CurrencyCode: currencyCode})
	if err != nil {
		t.Fatalf("CreateAccount(%q): %v", name, err)
	}

	return account
}

// wantKind checks that an error is a finance.Error of the given kind.
func wantKind(t *testing.T, label string, err error, kind finance.ErrorKind) {
	t.Helper()

	var financeErr *finance.Error
	if !errors.As(err, &financeErr) || financeErr.Kind != kind {
		t.Errorf("%s: err = %v, want a finance.Error of kind %d", label, err, kind)
	}
}

// everything gives a filter the date range that covers every date the tests use, unless it has
// a range of its own. The list needs a range.
func everything(filter finance.TransactionFilter) finance.TransactionFilter {
	if filter.From.IsZero() {
		filter.From = date(2000, time.January, 1)
	}

	if filter.To.IsZero() {
		filter.To = date(2100, time.January, 1)
	}

	return filter
}
