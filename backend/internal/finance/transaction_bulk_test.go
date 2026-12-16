package finance_test

import (
	"bytes"
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/odyssey/backend/internal/finance"
)

// transactionIDs returns the IDs of the transactions, in order.
func transactionIDs(list ...finance.Transaction) []uuid.UUID {
	ids := make([]uuid.UUID, len(list))
	for i, transaction := range list {
		ids[i] = transaction.ID
	}

	return ids
}

// mustGet reads a transaction and fails the test if it cannot.
func (f fixture) mustGet(t *testing.T, id uuid.UUID) finance.Transaction {
	t.Helper()

	transaction, err := f.service.GetTransaction(context.Background(), f.workspaceID, id)
	if err != nil {
		t.Fatalf("GetTransaction(%s): %v", id, err)
	}

	return transaction
}

// mustTag creates a tag and fails the test if it cannot.
func (f fixture) mustTag(t *testing.T, name string) uuid.UUID {
	t.Helper()

	tag, err := f.tasks.CreateTag(context.Background(), f.workspaceID, name)
	if err != nil {
		t.Fatalf("CreateTag(%q): %v", name, err)
	}

	return tag.ID
}

// wantMessage checks that an error's text contains the given text.
func wantMessage(t *testing.T, label string, err error, contains string) {
	t.Helper()

	if err == nil || !strings.Contains(err.Error(), contains) {
		t.Errorf("%s: err = %v, want it to contain %q", label, err, contains)
	}
}

// TestBulkUpdateTransactions checks that the category and account reach every transaction, that
// the other fields and the recurring link stay, and that the result follows the order of the IDs.
func TestBulkUpdateTransactions(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	bank := f.mustAddAccount(t, "HDFC", "")
	food := f.categories["Food and drink"].ID

	plain := f.expense(1000, date(2026, time.December, 1))
	plain.Payee, plain.Note = "Cafe", "lunch"

	repeating := f.expense(2000, date(2026, time.December, 2))
	repeating.Repeat = finance.Monthly

	a, b := f.mustCreate(t, plain), f.mustCreate(t, repeating)
	outside := f.mustCreate(t, f.expense(3000, date(2026, time.December, 3)))

	updated, err := f.service.BulkUpdateTransactions(ctx, f.workspaceID, transactionIDs(b, a), finance.BulkTransactionChanges{
		CategoryID: &food, AccountID: &bank.ID,
	})
	if err != nil {
		t.Fatalf("BulkUpdateTransactions: %v", err)
	}

	if got := transactionIDs(updated...); !slices.Equal(got, transactionIDs(b, a)) {
		t.Fatalf("result order = %v, want the order of the IDs %v", got, transactionIDs(b, a))
	}

	for _, transaction := range updated {
		if transaction.CategoryID == nil || *transaction.CategoryID != food || transaction.AccountID != bank.ID {
			t.Errorf("transaction %s = %+v, want the new category and account", transaction.ID, transaction)
		}
	}

	if updated[0].AmountMinor != 2000 || updated[0].RecurringRuleID == nil || *updated[0].RecurringRuleID != *b.RecurringRuleID {
		t.Errorf("repeating transaction = %+v, want its amount and recurring link kept", updated[0])
	}

	if updated[1].Payee != "Cafe" || updated[1].Note != "lunch" || updated[1].AmountMinor != 1000 || !updated[1].OccurredOn.Equal(a.OccurredOn) {
		t.Errorf("plain transaction = %+v, want payee, note, amount and date kept", updated[1])
	}

	rules, err := f.service.ListRecurringRules(ctx, f.workspaceID)
	if err != nil || len(rules) != 1 || rules[0].AccountID != f.cash.ID {
		t.Fatalf("rules = %+v, %v, want the one rule untouched", rules, err)
	}

	if got := f.mustGet(t, outside.ID); got.CategoryID != nil || got.AccountID != f.cash.ID {
		t.Errorf("a transaction outside the IDs changed: %+v", got)
	}

	cleared, err := f.service.BulkUpdateTransactions(ctx, f.workspaceID, transactionIDs(a, b), finance.BulkTransactionChanges{ClearCategory: true})
	if err != nil {
		t.Fatalf("clear the category: %v", err)
	}

	for _, transaction := range cleared {
		if transaction.CategoryID != nil || transaction.AccountID != bank.ID {
			t.Errorf("transaction %s = %+v, want no category and the account kept", transaction.ID, transaction)
		}
	}
}

// TestBulkUpdateTransactionsTags checks that adding is a union and removing is a difference.
func TestBulkUpdateTransactionsTags(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	red, blue, green := f.mustTag(t, "red"), f.mustTag(t, "blue"), f.mustTag(t, "green")

	withRed := f.expense(100, date(2026, time.December, 1))
	withRed.TagIDs = []uuid.UUID{red}

	a, b := f.mustCreate(t, withRed), f.mustCreate(t, f.expense(200, date(2026, time.December, 2)))

	added, err := f.service.BulkUpdateTransactions(ctx, f.workspaceID, transactionIDs(a, b), finance.BulkTransactionChanges{
		AddTagIDs: []uuid.UUID{red, blue, blue},
	})
	if err != nil {
		t.Fatalf("add tags: %v", err)
	}

	for _, transaction := range added {
		if len(transaction.TagIDs) != 2 || !slices.Contains(transaction.TagIDs, red) || !slices.Contains(transaction.TagIDs, blue) {
			t.Errorf("transaction %s tags = %v, want red and blue once each", transaction.ID, transaction.TagIDs)
		}
	}

	removed, err := f.service.BulkUpdateTransactions(ctx, f.workspaceID, transactionIDs(a, b), finance.BulkTransactionChanges{
		AddTagIDs: []uuid.UUID{green}, RemoveTagIDs: []uuid.UUID{red},
	})
	if err != nil {
		t.Fatalf("add and remove tags: %v", err)
	}

	for _, transaction := range removed {
		if len(transaction.TagIDs) != 2 || !slices.Contains(transaction.TagIDs, blue) || !slices.Contains(transaction.TagIDs, green) {
			t.Errorf("transaction %s tags = %v, want blue and green", transaction.ID, transaction.TagIDs)
		}
	}

	_, err = f.service.BulkUpdateTransactions(ctx, f.workspaceID, transactionIDs(a), finance.BulkTransactionChanges{AddTagIDs: []uuid.UUID{uuid.New()}})
	wantKind(t, "unknown tag to add", err, finance.KindInvalid)

	_, err = f.service.BulkUpdateTransactions(ctx, f.workspaceID, transactionIDs(a), finance.BulkTransactionChanges{RemoveTagIDs: []uuid.UUID{uuid.New()}})
	wantKind(t, "unknown tag to remove", err, finance.KindInvalid)

	_, err = f.service.BulkUpdateTransactions(ctx, f.workspaceID, transactionIDs(a), finance.BulkTransactionChanges{
		AddTagIDs: []uuid.UUID{green}, RemoveTagIDs: []uuid.UUID{green},
	})
	wantKind(t, "tag both added and removed", err, finance.KindInvalid)
}

// TestBulkUpdateTransactionsWithATransfer checks that a category cannot be set while a transfer is
// among the transactions, that clearing one is a no-op for it, and the account rules of a transfer.
func TestBulkUpdateTransactionsWithATransfer(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	bank := f.mustAddAccount(t, "HDFC", "")
	usd := f.mustAddAccount(t, "Dollars", "USD")
	food := f.categories["Food and drink"].ID

	expense := f.expense(100, date(2026, time.December, 1))
	expense.CategoryID = &food

	transfer := finance.TransactionInput{
		Kind: finance.Transfer, AmountMinor: 500, OccurredOn: date(2026, time.December, 2),
		AccountID: f.cash.ID, ToAccountID: &bank.ID, Payee: "Move",
	}

	a, b := f.mustCreate(t, f.expense(100, date(2026, time.December, 1))), f.mustCreate(t, transfer)
	withCategory := f.mustCreate(t, expense)

	groceries := f.categories["Groceries"].ID

	_, err := f.service.BulkUpdateTransactions(ctx, f.workspaceID, transactionIDs(a, b), finance.BulkTransactionChanges{CategoryID: &groceries})
	wantKind(t, "category for a transfer", err, finance.KindInvalid)
	wantMessage(t, "category for a transfer", err, `"Move"`)
	wantMessage(t, "category for a transfer", err, b.ID.String())

	if got := f.mustGet(t, a.ID); got.CategoryID != nil {
		t.Errorf("the expense got a category although the batch failed: %+v", got)
	}

	cleared, err := f.service.BulkUpdateTransactions(ctx, f.workspaceID, transactionIDs(withCategory, b), finance.BulkTransactionChanges{ClearCategory: true})
	if err != nil {
		t.Fatalf("clear the category with a transfer in the selection: %v", err)
	}

	if cleared[0].CategoryID != nil || cleared[1].Kind != finance.Transfer || cleared[1].CategoryID != nil {
		t.Errorf("cleared = %+v, want the expense cleared and the transfer as it was", cleared)
	}

	// A transfer cannot move onto its own target account or to an account in another currency.
	_, err = f.service.BulkUpdateTransactions(ctx, f.workspaceID, transactionIDs(a, b), finance.BulkTransactionChanges{AccountID: &bank.ID})
	wantKind(t, "transfer onto its target", err, finance.KindInvalid)

	_, err = f.service.BulkUpdateTransactions(ctx, f.workspaceID, transactionIDs(a, b), finance.BulkTransactionChanges{AccountID: &usd.ID})
	wantKind(t, "transfer across currencies", err, finance.KindInvalid)

	if got := f.mustGet(t, a.ID); got.AccountID != f.cash.ID {
		t.Errorf("the expense moved although the batch failed: %+v", got)
	}

	// Without the transfer the same move is fine, and an expense may change currency.
	moved, err := f.service.BulkUpdateTransactions(ctx, f.workspaceID, transactionIDs(a), finance.BulkTransactionChanges{AccountID: &usd.ID})
	if err != nil || moved[0].AccountID != usd.ID || moved[0].CurrencyCode != "USD" {
		t.Fatalf("moving an expense = %+v, %v, want it in the USD account", moved, err)
	}
}

// TestBulkUpdateTransactionsIsAllOrNothing checks that a missing transaction, or one that breaks a
// rule, leaves every other transaction as it was.
func TestBulkUpdateTransactionsIsAllOrNothing(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	bank := f.mustAddAccount(t, "HDFC", "")
	food := f.categories["Food and drink"].ID

	good := f.mustCreate(t, f.expense(100, date(2026, time.December, 1)))
	transfer := f.mustCreate(t, finance.TransactionInput{
		Kind: finance.Transfer, AmountMinor: 500, OccurredOn: date(2026, time.December, 2), AccountID: f.cash.ID, ToAccountID: &bank.ID,
	})

	before := f.mustGet(t, good.ID)

	cases := []struct {
		name string
		ids  []uuid.UUID
		kind finance.ErrorKind
	}{
		{"missing ID", []uuid.UUID{good.ID, uuid.New()}, finance.KindNotFound},
		{"transaction that breaks a rule", []uuid.UUID{good.ID, transfer.ID}, finance.KindInvalid},
	}

	for _, c := range cases {
		_, err := f.service.BulkUpdateTransactions(ctx, f.workspaceID, c.ids, finance.BulkTransactionChanges{CategoryID: &food})
		wantKind(t, c.name, err, c.kind)

		after := f.mustGet(t, good.ID)
		if after.CategoryID != nil || !after.UpdatedAt.Equal(before.UpdatedAt) {
			t.Errorf("%s: the good transaction changed: %+v, want %+v", c.name, after, before)
		}
	}
}

// TestBulkTransactionsStayInTheirWorkspace checks that a transaction of another workspace is not
// found, whatever the operation, and is not touched.
func TestBulkTransactionsStayInTheirWorkspace(t *testing.T) {
	f := newFixture(t)
	other := newFixture(t)
	ctx := context.Background()
	food := f.categories["Food and drink"].ID

	mine, theirs := f.mustCreate(t, f.expense(100, date(2026, time.December, 1))), other.mustCreate(t, other.expense(100, date(2026, time.December, 1)))

	_, err := f.service.BulkUpdateTransactions(ctx, f.workspaceID, transactionIDs(mine, theirs), finance.BulkTransactionChanges{CategoryID: &food})
	wantKind(t, "update", err, finance.KindNotFound)

	wantKind(t, "delete", f.service.BulkDeleteTransactions(ctx, f.workspaceID, transactionIDs(mine, theirs)), finance.KindNotFound)

	if got := f.mustGet(t, mine.ID); got.CategoryID != nil {
		t.Errorf("my transaction = %+v, want it unchanged", got)
	}

	if got := other.mustGet(t, theirs.ID); got.CategoryID != nil {
		t.Errorf("their transaction = %+v, want it unchanged and still there", got)
	}

	// A category, account or tag of another workspace cannot be used either.
	foreignCategory, foreignAccount := other.categories["Housing"].ID, other.cash.ID

	_, err = f.service.BulkUpdateTransactions(ctx, f.workspaceID, transactionIDs(mine), finance.BulkTransactionChanges{CategoryID: &foreignCategory})
	wantKind(t, "category of another workspace", err, finance.KindInvalid)

	_, err = f.service.BulkUpdateTransactions(ctx, f.workspaceID, transactionIDs(mine), finance.BulkTransactionChanges{AccountID: &foreignAccount})
	wantKind(t, "account of another workspace", err, finance.KindInvalid)

	_, err = f.service.BulkUpdateTransactions(ctx, f.workspaceID, transactionIDs(mine), finance.BulkTransactionChanges{
		AddTagIDs: []uuid.UUID{other.mustTag(t, "foreign")},
	})
	wantKind(t, "tag of another workspace", err, finance.KindInvalid)
}

// TestBulkTransactionsRejectBadRequests checks the rules on the IDs and on the changes.
func TestBulkTransactionsRejectBadRequests(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	food := f.categories["Food and drink"].ID

	transaction := f.mustCreate(t, f.expense(100, date(2026, time.December, 1)))
	one := transactionIDs(transaction)

	tooMany := make([]uuid.UUID, 201)
	for i := range tooMany {
		tooMany[i] = uuid.New()
	}

	changes := finance.BulkTransactionChanges{CategoryID: &food}

	idCases := []struct {
		name string
		ids  []uuid.UUID
	}{
		{"no IDs", nil},
		{"empty IDs", []uuid.UUID{}},
		{"201 IDs", tooMany},
		{"a duplicate ID", []uuid.UUID{transaction.ID, transaction.ID}},
	}

	for _, c := range idCases {
		_, err := f.service.BulkUpdateTransactions(ctx, f.workspaceID, c.ids, changes)
		wantKind(t, "update with "+c.name, err, finance.KindInvalid)

		wantKind(t, "delete with "+c.name, f.service.BulkDeleteTransactions(ctx, f.workspaceID, c.ids), finance.KindInvalid)
	}

	// Exactly 200 IDs is allowed: they are all unknown, so the request fails as not found.
	_, err := f.service.BulkUpdateTransactions(ctx, f.workspaceID, tooMany[:200], changes)
	wantKind(t, "200 IDs", err, finance.KindNotFound)

	unknown := uuid.New()

	changeCases := []struct {
		name    string
		changes finance.BulkTransactionChanges
	}{
		{"no changes", finance.BulkTransactionChanges{}},
		{"only empty lists", finance.BulkTransactionChanges{AddTagIDs: []uuid.UUID{}, RemoveTagIDs: []uuid.UUID{}}},
		{"category and clear category", finance.BulkTransactionChanges{CategoryID: &food, ClearCategory: true}},
		{"unknown category", finance.BulkTransactionChanges{CategoryID: &unknown}},
		{"unknown account", finance.BulkTransactionChanges{AccountID: &unknown}},
	}

	for _, c := range changeCases {
		_, err := f.service.BulkUpdateTransactions(ctx, f.workspaceID, one, c.changes)
		wantKind(t, c.name, err, finance.KindInvalid)
	}

	if got := f.mustGet(t, transaction.ID); got.CategoryID != nil {
		t.Errorf("transaction = %+v, want it unchanged after every refused request", got)
	}
}

// TestBulkDeleteTransactions checks that transactions go with their tag links and receipts, that
// the receipt files go only when the batch succeeds, and that one missing ID removes nothing.
func TestBulkDeleteTransactions(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	tag := f.mustTag(t, "trip")

	tagged := f.expense(100, date(2026, time.December, 1))
	tagged.TagIDs = []uuid.UUID{tag}

	a, b, kept := f.mustCreate(t, tagged), f.mustCreate(t, f.expense(200, date(2026, time.December, 2))), f.mustCreate(t, f.expense(300, date(2026, time.December, 3)))

	for _, transaction := range []finance.Transaction{a, b, kept} {
		_, err := f.service.PutReceipt(ctx, f.workspaceID, transaction.ID, "bill.pdf", bytes.NewReader(pdfFile))
		if err != nil {
			t.Fatal(err)
		}
	}

	wantKind(t, "missing ID", f.service.BulkDeleteTransactions(ctx, f.workspaceID, []uuid.UUID{a.ID, uuid.New()}), finance.KindNotFound)

	list, err := f.service.ListTransactions(ctx, f.workspaceID, everything(finance.TransactionFilter{}))
	if err != nil || len(list) != 3 || len(f.storedFiles(t)) != 3 {
		t.Fatalf("after a refused delete: %d transactions, %d files, %v, want 3 and 3", len(list), len(f.storedFiles(t)), err)
	}

	err = f.service.BulkDeleteTransactions(ctx, f.workspaceID, transactionIDs(a, b))
	if err != nil {
		t.Fatalf("BulkDeleteTransactions: %v", err)
	}

	list, err = f.service.ListTransactions(ctx, f.workspaceID, everything(finance.TransactionFilter{}))
	if err != nil || len(list) != 1 || list[0].ID != kept.ID {
		t.Fatalf("transactions after delete = %v, %v, want only the kept one", list, err)
	}

	if files := f.storedFiles(t); len(files) != 1 {
		t.Errorf("files = %v, want only the kept transaction's receipt", files)
	}

	withTag, err := f.service.ListTransactions(ctx, f.workspaceID, everything(finance.TransactionFilter{TagID: &tag}))
	if err != nil || len(withTag) != 0 {
		t.Errorf("transactions with the tag = %v, %v, want none", withTag, err)
	}

	wantKind(t, "delete again", f.service.BulkDeleteTransactions(ctx, f.workspaceID, transactionIDs(a)), finance.KindNotFound)
}
