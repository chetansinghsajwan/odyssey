package finance_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/odyssey/backend/internal/finance"
)

// TestNewWorkspaceHasPresets checks the categories and the account a new workspace starts with.
func TestNewWorkspaceHasPresets(t *testing.T) {
	f := newFixture(t)

	if f.cash.Name != "Cash" || f.cash.Kind != finance.AccountCash || f.cash.CurrencyCode != "INR" {
		t.Errorf("account = %+v, want Cash, cash, INR", f.cash)
	}

	want := map[string]int{
		"Housing": 1, "Food and drink": 2, "Groceries": 3, "Transport": 4,
		"Entertainment": 5, "Bills": 6, "Income": 3,
	}

	if len(f.categories) != len(want) {
		t.Fatalf("got %d categories, want %d", len(f.categories), len(want))
	}

	for name, color := range want {
		if f.categories[name].ColorIndex != color {
			t.Errorf("category %s color = %d, want %d", name, f.categories[name].ColorIndex, color)
		}
	}
}

// TestAccountCrud checks adding, changing and removing an account, its validation, and that a
// used account cannot be removed or change its currency.
func TestAccountCrud(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	bank := f.mustAddAccount(t, "HDFC", "")
	if bank.CurrencyCode != "INR" {
		t.Errorf("default currency = %s, want INR", bank.CurrencyCode)
	}

	usd := f.mustAddAccount(t, "Wise", "usd")
	if usd.CurrencyCode != "USD" {
		t.Errorf("currency = %s, want USD (upper-cased)", usd.CurrencyCode)
	}

	_, err := f.service.CreateAccount(ctx, f.workspaceID, finance.AccountInput{Name: "hdfc", Kind: finance.AccountBank})
	wantKind(t, "duplicate name", err, finance.KindConflict)

	_, err = f.service.CreateAccount(ctx, f.workspaceID, finance.AccountInput{Name: " ", Kind: finance.AccountBank})
	wantKind(t, "empty name", err, finance.KindInvalid)

	_, err = f.service.CreateAccount(ctx, f.workspaceID, finance.AccountInput{Name: "X", Kind: "piggy"})
	wantKind(t, "unknown kind", err, finance.KindInvalid)

	_, err = f.service.CreateAccount(ctx, f.workspaceID, finance.AccountInput{Name: "X", Kind: finance.AccountBank, CurrencyCode: "RUPEES"})
	wantKind(t, "bad currency", err, finance.KindInvalid)

	renamed, err := f.service.UpdateAccount(ctx, f.workspaceID, bank.ID,
		finance.AccountInput{Name: "HDFC Savings", Kind: finance.AccountBank, CurrencyCode: "INR"})
	if err != nil || renamed.Name != "HDFC Savings" {
		t.Fatalf("UpdateAccount = %+v, %v", renamed, err)
	}

	_, err = f.service.UpdateAccount(ctx, f.workspaceID, uuid.New(), finance.AccountInput{Name: "Ghost", Kind: finance.AccountCash})
	wantKind(t, "update unknown", err, finance.KindNotFound)

	f.mustCreate(t, finance.TransactionInput{Kind: finance.Expense, AmountMinor: 100, OccurredOn: date(2026, 12, 1), AccountID: bank.ID})

	err = f.service.DeleteAccount(ctx, f.workspaceID, bank.ID)
	wantKind(t, "delete used account", err, finance.KindConflict)

	_, err = f.service.UpdateAccount(ctx, f.workspaceID, bank.ID,
		finance.AccountInput{Name: "HDFC Savings", Kind: finance.AccountBank, CurrencyCode: "USD"})
	wantKind(t, "currency change while used", err, finance.KindConflict)

	err = f.service.DeleteAccount(ctx, f.workspaceID, usd.ID)
	if err != nil {
		t.Fatalf("DeleteAccount(unused): %v", err)
	}

	err = f.service.DeleteAccount(ctx, f.workspaceID, usd.ID)
	wantKind(t, "delete twice", err, finance.KindNotFound)

	// A rule alone, without a transaction, also keeps an account in use.
	rules := f.mustAddAccount(t, "Rules only", "")
	repeating := finance.TransactionInput{
		Kind: finance.Expense, AmountMinor: 100, OccurredOn: date(2026, 12, 1), AccountID: rules.ID, Repeat: finance.Monthly,
	}
	created := f.mustCreate(t, repeating)

	err = f.service.DeleteRecurringRule(ctx, f.workspaceID, *created.RecurringRuleID)
	if err != nil {
		t.Fatal(err)
	}

	err = f.service.DeleteTransaction(ctx, f.workspaceID, created.ID)
	if err != nil {
		t.Fatal(err)
	}

	err = f.service.DeleteAccount(ctx, f.workspaceID, rules.ID)
	if err != nil {
		t.Fatalf("DeleteAccount after its rule and transaction went: %v", err)
	}
}

// TestCategoryCrud checks adding, changing and validating categories.
func TestCategoryCrud(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	category, err := f.service.CreateCategory(ctx, f.workspaceID, finance.CategoryInput{Name: "Pets", ColorIndex: 4})
	if err != nil || category.Name != "Pets" {
		t.Fatalf("CreateCategory = %+v, %v", category, err)
	}

	_, err = f.service.CreateCategory(ctx, f.workspaceID, finance.CategoryInput{Name: "pets", ColorIndex: 1})
	wantKind(t, "duplicate name", err, finance.KindConflict)

	for _, color := range []int{0, 7, -1} {
		_, err = f.service.CreateCategory(ctx, f.workspaceID, finance.CategoryInput{Name: "Odd", ColorIndex: color})
		wantKind(t, "bad color", err, finance.KindInvalid)
	}

	_, err = f.service.CreateCategory(ctx, f.workspaceID, finance.CategoryInput{Name: "", ColorIndex: 1})
	wantKind(t, "empty name", err, finance.KindInvalid)

	changed, err := f.service.UpdateCategory(ctx, f.workspaceID, category.ID, finance.CategoryInput{Name: "Pet care", ColorIndex: 2})
	if err != nil || changed.Name != "Pet care" || changed.ColorIndex != 2 {
		t.Fatalf("UpdateCategory = %+v, %v", changed, err)
	}

	_, err = f.service.UpdateCategory(ctx, f.workspaceID, uuid.New(), finance.CategoryInput{Name: "Ghost", ColorIndex: 1})
	wantKind(t, "update unknown", err, finance.KindNotFound)

	err = f.service.DeleteCategory(ctx, f.workspaceID, uuid.New())
	wantKind(t, "delete unknown", err, finance.KindNotFound)
}
