package finance_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/odyssey/backend/internal/finance"
)

// TestTransactionCrud checks creating, reading, changing and removing a transaction with a
// category and a tag.
func TestTransactionCrud(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	tag, err := f.tasks.CreateTag(ctx, f.workspaceID, "trip")
	if err != nil {
		t.Fatal(err)
	}

	groceries := f.categories["Groceries"].ID

	in := f.expense(45050, date(2026, time.December, 10))
	in.CategoryID = &groceries
	in.Payee = "  BigBasket "
	in.Note = "weekly"
	in.TagIDs = []uuid.UUID{tag.ID, tag.ID}

	created := f.mustCreate(t, in)

	if created.Payee != "BigBasket" || created.CurrencyCode != "INR" || created.AmountMinor != 45050 {
		t.Errorf("created = %+v", created)
	}

	if len(created.TagIDs) != 1 || created.TagIDs[0] != tag.ID {
		t.Errorf("tags = %v, want the one tag once", created.TagIDs)
	}

	if created.RecurringRuleID != nil || created.Receipt != nil || created.ToAccountID != nil {
		t.Errorf("created has recurring, receipt or target: %+v", created)
	}

	in.AmountMinor = 50000
	in.Kind = finance.Income
	in.CategoryID = nil
	in.TagIDs = nil

	updated, err := f.service.UpdateTransaction(ctx, f.workspaceID, created.ID, in)
	if err != nil {
		t.Fatalf("UpdateTransaction: %v", err)
	}

	if updated.Kind != finance.Income || updated.AmountMinor != 50000 || updated.CategoryID != nil || len(updated.TagIDs) != 0 {
		t.Errorf("updated = %+v", updated)
	}

	err = f.service.DeleteTransaction(ctx, f.workspaceID, created.ID)
	if err != nil {
		t.Fatalf("DeleteTransaction: %v", err)
	}

	_, err = f.service.GetTransaction(ctx, f.workspaceID, created.ID)
	wantKind(t, "get deleted", err, finance.KindNotFound)

	err = f.service.DeleteTransaction(ctx, f.workspaceID, created.ID)
	wantKind(t, "delete twice", err, finance.KindNotFound)

	_, err = f.service.UpdateTransaction(ctx, f.workspaceID, created.ID, in)
	wantKind(t, "update deleted", err, finance.KindNotFound)
}

// TestTransactionValidation checks the rules a transaction must meet.
func TestTransactionValidation(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	other := f.mustAddAccount(t, "Other", "")
	usd := f.mustAddAccount(t, "Dollars", "USD")
	food := f.categories["Food and drink"].ID
	today := date(2026, time.December, 10)

	cases := []struct {
		name   string
		change func(in *finance.TransactionInput)
	}{
		{"zero amount", func(in *finance.TransactionInput) { in.AmountMinor = 0 }},
		{"negative amount", func(in *finance.TransactionInput) { in.AmountMinor = -5 }},
		{"huge amount", func(in *finance.TransactionInput) { in.AmountMinor = 1 << 60 }},
		{"unknown kind", func(in *finance.TransactionInput) { in.Kind = "gift" }},
		{"unknown account", func(in *finance.TransactionInput) { in.AccountID = uuid.New() }},
		{"unknown category", func(in *finance.TransactionInput) { id := uuid.New(); in.CategoryID = &id }},
		{"unknown tag", func(in *finance.TransactionInput) { in.TagIDs = []uuid.UUID{uuid.New()} }},
		{"unknown repeat", func(in *finance.TransactionInput) { in.Repeat = "daily" }},
		{"target on an expense", func(in *finance.TransactionInput) { in.ToAccountID = &other.ID }},
		{"transfer without target", func(in *finance.TransactionInput) { in.Kind = finance.Transfer }},
		{"transfer to itself", func(in *finance.TransactionInput) { in.Kind = finance.Transfer; in.ToAccountID = &f.cash.ID }},
		{"transfer with category", func(in *finance.TransactionInput) {
			in.Kind = finance.Transfer
			in.ToAccountID = &other.ID
			in.CategoryID = &food
		}},
		{"transfer across currencies", func(in *finance.TransactionInput) { in.Kind = finance.Transfer; in.ToAccountID = &usd.ID }},
		{"transfer to unknown account", func(in *finance.TransactionInput) {
			id := uuid.New()
			in.Kind = finance.Transfer
			in.ToAccountID = &id
		}},
	}

	for _, c := range cases {
		in := f.expense(100, today)
		c.change(&in)

		_, err := f.service.CreateTransaction(ctx, f.workspaceID, in)
		wantKind(t, c.name, err, finance.KindInvalid)
	}
}

// TestTransfer checks a transfer is one row with two accounts and no category.
func TestTransfer(t *testing.T) {
	f := newFixture(t)
	bank := f.mustAddAccount(t, "Bank", "")

	transfer := f.mustCreate(t, finance.TransactionInput{
		Kind: finance.Transfer, AmountMinor: 250000, OccurredOn: date(2026, time.December, 5),
		AccountID: f.cash.ID, ToAccountID: &bank.ID,
	})

	if transfer.ToAccountID == nil || *transfer.ToAccountID != bank.ID || transfer.CategoryID != nil || transfer.AccountID != f.cash.ID {
		t.Errorf("transfer = %+v", transfer)
	}

	// The transfer shows under both accounts.
	for _, account := range []uuid.UUID{f.cash.ID, bank.ID} {
		list, err := f.service.ListTransactions(context.Background(), f.workspaceID, everything(finance.TransactionFilter{AccountID: &account}))
		if err != nil || len(list) != 1 || list[0].ID != transfer.ID {
			t.Errorf("list for account %s = %d rows, %v, want the transfer", account, len(list), err)
		}
	}
}

// TestListTransactionsFilters checks every filter and the order of the list.
func TestListTransactionsFilters(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	bank := f.mustAddAccount(t, "Bank", "")

	tag, err := f.tasks.CreateTag(ctx, f.workspaceID, "work")
	if err != nil {
		t.Fatal(err)
	}

	food, transport := f.categories["Food and drink"].ID, f.categories["Transport"].ID

	lunch := f.expense(30000, date(2026, time.December, 3))
	lunch.CategoryID, lunch.Payee, lunch.TagIDs = &food, "Cafe Coffee Day", []uuid.UUID{tag.ID}
	lunchTx := f.mustCreate(t, lunch)

	cab := f.expense(25000, date(2026, time.December, 9))
	cab.CategoryID, cab.Payee, cab.Note, cab.AccountID = &transport, "Uber", "airport RUN", bank.ID
	cabTx := f.mustCreate(t, cab)

	salary := f.mustCreate(t, finance.TransactionInput{
		Kind: finance.Income, AmountMinor: 9000000, OccurredOn: date(2026, time.December, 9), AccountID: bank.ID, Payee: "Acme",
	})

	// Created later on the same date, so it comes before the cab.
	later := f.mustCreate(t, f.expense(100, date(2026, time.December, 9)))

	all, err := f.service.ListTransactions(ctx, f.workspaceID, everything(finance.TransactionFilter{}))
	if err != nil {
		t.Fatal(err)
	}

	order := []uuid.UUID{later.ID, salary.ID, cabTx.ID, lunchTx.ID}
	if len(all) != len(order) {
		t.Fatalf("got %d transactions, want %d", len(all), len(order))
	}

	for i, id := range order {
		if all[i].ID != id {
			t.Errorf("position %d = %s, want %s (date descending, then created descending)", i, all[i].ID, id)
		}
	}

	from, to := date(2026, time.December, 4), date(2026, time.December, 9)
	income := finance.Income

	cases := []struct {
		name   string
		filter finance.TransactionFilter
		want   []uuid.UUID
	}{
		{"from", finance.TransactionFilter{From: from}, []uuid.UUID{later.ID, salary.ID, cabTx.ID}},
		{"to", finance.TransactionFilter{To: from}, []uuid.UUID{lunchTx.ID}},
		{"from and to", finance.TransactionFilter{From: from, To: to}, []uuid.UUID{later.ID, salary.ID, cabTx.ID}},
		{"account", finance.TransactionFilter{AccountID: &bank.ID}, []uuid.UUID{salary.ID, cabTx.ID}},
		{"category", finance.TransactionFilter{CategoryID: &food}, []uuid.UUID{lunchTx.ID}},
		{"tag", finance.TransactionFilter{TagID: &tag.ID}, []uuid.UUID{lunchTx.ID}},
		{"kind", finance.TransactionFilter{Kind: income}, []uuid.UUID{salary.ID}},
		{"search payee, any case", finance.TransactionFilter{Search: "coffee"}, []uuid.UUID{lunchTx.ID}},
		{"search note, any case", finance.TransactionFilter{Search: "Run"}, []uuid.UUID{cabTx.ID}},
		{"search with wildcard characters", finance.TransactionFilter{Search: "%"}, nil},
		{"nothing matches", finance.TransactionFilter{Search: "zzz"}, nil},
	}

	for _, c := range cases {
		got, err := f.service.ListTransactions(ctx, f.workspaceID, everything(c.filter))
		if err != nil {
			t.Errorf("%s: %v", c.name, err)

			continue
		}

		if len(got) != len(c.want) {
			t.Errorf("%s: got %d transactions, want %d", c.name, len(got), len(c.want))

			continue
		}

		for i, id := range c.want {
			if got[i].ID != id {
				t.Errorf("%s: position %d = %s, want %s", c.name, i, got[i].ID, id)
			}
		}
	}

	_, err = f.service.ListTransactions(ctx, f.workspaceID, everything(finance.TransactionFilter{Kind: "gift"}))
	wantKind(t, "unknown kind filter", err, finance.KindInvalid)
}

// TestTagDeleteRemovesTransactionTags checks that deleting a tag takes it off transactions and
// rules.
func TestTagDeleteRemovesTransactionTags(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	tag, err := f.tasks.CreateTag(ctx, f.workspaceID, "temp")
	if err != nil {
		t.Fatal(err)
	}

	in := f.expense(100, date(2026, time.December, 1))
	in.TagIDs, in.Repeat = []uuid.UUID{tag.ID}, finance.Weekly
	created := f.mustCreate(t, in)

	err = f.tasks.DeleteTag(ctx, f.workspaceID, tag.ID)
	if err != nil {
		t.Fatal(err)
	}

	got, err := f.service.GetTransaction(ctx, f.workspaceID, created.ID)
	if err != nil || len(got.TagIDs) != 0 {
		t.Errorf("transaction tags = %v, %v, want none", got.TagIDs, err)
	}

	rules, err := f.service.ListRecurringRules(ctx, f.workspaceID)
	if err != nil || len(rules) != 1 || len(rules[0].TagIDs) != 0 {
		t.Errorf("rules = %+v, %v, want one without tags", rules, err)
	}
}

// TestOtherWorkspaceIsolation checks that one workspace cannot see or change another's rows, and
// cannot use them in its own transactions.
func TestOtherWorkspaceIsolation(t *testing.T) {
	mine, theirs := newFixture(t), newFixture(t)
	ctx := context.Background()

	owned := theirs.mustCreate(t, theirs.expense(100, date(2026, time.December, 1)))

	_, err := mine.service.GetTransaction(ctx, mine.workspaceID, owned.ID)
	wantKind(t, "get", err, finance.KindNotFound)

	_, err = mine.service.UpdateTransaction(ctx, mine.workspaceID, owned.ID, mine.expense(5, date(2026, time.December, 2)))
	wantKind(t, "update", err, finance.KindNotFound)

	err = mine.service.DeleteTransaction(ctx, mine.workspaceID, owned.ID)
	wantKind(t, "delete", err, finance.KindNotFound)

	_, err = mine.service.UpdateAccount(ctx, mine.workspaceID, theirs.cash.ID, finance.AccountInput{Name: "Mine now", Kind: finance.AccountCash})
	wantKind(t, "update account", err, finance.KindNotFound)

	err = mine.service.DeleteAccount(ctx, mine.workspaceID, theirs.cash.ID)
	wantKind(t, "delete account", err, finance.KindNotFound)

	err = mine.service.DeleteCategory(ctx, mine.workspaceID, theirs.categories["Housing"].ID)
	wantKind(t, "delete category", err, finance.KindNotFound)

	_, err = mine.service.PutBudget(ctx, mine.workspaceID, theirs.categories["Housing"].ID, finance.BudgetInput{AmountMinor: 100})
	wantKind(t, "budget for their category", err, finance.KindNotFound)

	_, err = mine.service.GetReceipt(ctx, mine.workspaceID, owned.ID)
	wantKind(t, "receipt", err, finance.KindNotFound)

	// Their account or category is not usable in my transaction.
	in := mine.expense(100, date(2026, time.December, 1))
	in.AccountID = theirs.cash.ID

	_, err = mine.service.CreateTransaction(ctx, mine.workspaceID, in)
	wantKind(t, "use their account", err, finance.KindInvalid)

	in = mine.expense(100, date(2026, time.December, 1))
	their := theirs.categories["Housing"].ID
	in.CategoryID = &their

	_, err = mine.service.CreateTransaction(ctx, mine.workspaceID, in)
	wantKind(t, "use their category", err, finance.KindInvalid)

	list, err := mine.service.ListTransactions(ctx, mine.workspaceID, everything(finance.TransactionFilter{}))
	if err != nil || len(list) != 0 {
		t.Errorf("my list = %d rows, %v, want none", len(list), err)
	}
}
