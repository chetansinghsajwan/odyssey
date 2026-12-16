package finance_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/odyssey/backend/internal/finance"
)

// TestBudgetPutIsAnUpsert checks that a category has one budget, that putting again replaces the
// amount, and that the amount is validated.
func TestBudgetPutIsAnUpsert(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	food := f.categories["Food and drink"].ID

	first, err := f.service.PutBudget(ctx, f.workspaceID, food, finance.BudgetInput{AmountMinor: 500000})
	if err != nil || first.AmountMinor != 500000 || first.CurrencyCode != "INR" || first.CategoryID != food {
		t.Fatalf("PutBudget = %+v, %v", first, err)
	}

	second, err := f.service.PutBudget(ctx, f.workspaceID, food, finance.BudgetInput{AmountMinor: 750000})
	if err != nil || second.AmountMinor != 750000 {
		t.Fatalf("PutBudget again = %+v, %v", second, err)
	}

	list, err := f.service.ListBudgets(ctx, f.workspaceID)
	if err != nil || len(list) != 1 || list[0].AmountMinor != 750000 {
		t.Fatalf("ListBudgets = %+v, %v, want one budget of 750000", list, err)
	}

	for _, amount := range []int64{0, -1} {
		_, err = f.service.PutBudget(ctx, f.workspaceID, food, finance.BudgetInput{AmountMinor: amount})
		wantKind(t, "bad amount", err, finance.KindInvalid)
	}

	_, err = f.service.PutBudget(ctx, f.workspaceID, uuid.New(), finance.BudgetInput{AmountMinor: 100})
	wantKind(t, "unknown category", err, finance.KindNotFound)

	err = f.service.DeleteBudget(ctx, f.workspaceID, food)
	if err != nil {
		t.Fatalf("DeleteBudget: %v", err)
	}

	err = f.service.DeleteBudget(ctx, f.workspaceID, food)
	wantKind(t, "delete twice", err, finance.KindNotFound)
}

// TestCategoryDeleteEffects checks that deleting a category clears it from transactions and rules
// and removes its budget, and leaves other categories alone.
func TestCategoryDeleteEffects(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	food, bills := f.categories["Food and drink"].ID, f.categories["Bills"].ID

	in := f.expense(100, date(2026, time.December, 1))
	in.CategoryID, in.Repeat = &food, finance.Monthly
	foodTx := f.mustCreate(t, in)

	in.CategoryID, in.Repeat = &bills, ""
	billsTx := f.mustCreate(t, in)

	for _, id := range []uuid.UUID{food, bills} {
		_, err := f.service.PutBudget(ctx, f.workspaceID, id, finance.BudgetInput{AmountMinor: 1000})
		if err != nil {
			t.Fatal(err)
		}
	}

	err := f.service.DeleteCategory(ctx, f.workspaceID, food)
	if err != nil {
		t.Fatalf("DeleteCategory: %v", err)
	}

	got, err := f.service.GetTransaction(ctx, f.workspaceID, foodTx.ID)
	if err != nil || got.CategoryID != nil {
		t.Errorf("transaction category = %v, %v, want none", got.CategoryID, err)
	}

	got, err = f.service.GetTransaction(ctx, f.workspaceID, billsTx.ID)
	if err != nil || got.CategoryID == nil || *got.CategoryID != bills {
		t.Errorf("other transaction category = %v, %v, want Bills", got.CategoryID, err)
	}

	rules, err := f.service.ListRecurringRules(ctx, f.workspaceID)
	if err != nil || len(rules) != 1 || rules[0].CategoryID != nil {
		t.Errorf("rules = %+v, %v, want one with no category", rules, err)
	}

	budgets, err := f.service.ListBudgets(ctx, f.workspaceID)
	if err != nil || len(budgets) != 1 || budgets[0].CategoryID != bills {
		t.Errorf("budgets = %+v, %v, want only the Bills budget", budgets, err)
	}

	categories, err := f.service.ListCategories(ctx, f.workspaceID)
	if err != nil || len(categories) != 6 {
		t.Errorf("categories = %d, %v, want 6", len(categories), err)
	}
}
