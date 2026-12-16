package finance_test

import (
	"context"
	"testing"
	"time"

	"github.com/chetansinghsajwan/odyssey/backend/internal/finance"
	"github.com/chetansinghsajwan/odyssey/backend/internal/workspaces"
)

// TestWorkspaceCurrencyIsTheDefault checks that an account, a budget and a report that name no
// currency use the workspace's, that a named currency wins, and that changing the workspace's
// currency leaves what exists alone.
func TestWorkspaceCurrencyIsTheDefault(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	euro := "EUR"

	_, err := workspaces.NewStore(f.pool).UpdateSettings(ctx, f.workspaceID, &euro)
	if err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}

	if f.cash.CurrencyCode != "INR" {
		t.Fatalf("the Cash account = %s, want it unchanged in INR", f.cash.CurrencyCode)
	}

	bank := f.mustAddAccount(t, "Euro bank", "")
	if bank.CurrencyCode != "EUR" {
		t.Errorf("account currency = %s, want the workspace's EUR", bank.CurrencyCode)
	}

	pound := f.mustAddAccount(t, "Pound bank", "gbp")
	if pound.CurrencyCode != "GBP" {
		t.Errorf("account currency = %s, want the named GBP", pound.CurrencyCode)
	}

	// Changing an account without a currency puts it on the workspace's, as creating one does.
	moved, err := f.service.UpdateAccount(ctx, f.workspaceID, bank.ID, finance.AccountInput{Name: "Euro bank", Kind: finance.AccountBank})
	if err != nil || moved.CurrencyCode != "EUR" {
		t.Errorf("UpdateAccount = %+v, %v, want EUR", moved, err)
	}

	food := f.categories["Food and drink"].ID

	budget, err := f.service.PutBudget(ctx, f.workspaceID, food, finance.BudgetInput{AmountMinor: 1000})
	if err != nil || budget.CurrencyCode != "EUR" {
		t.Errorf("PutBudget = %+v, %v, want EUR", budget, err)
	}

	budget, err = f.service.PutBudget(ctx, f.workspaceID, food, finance.BudgetInput{AmountMinor: 2000, CurrencyCode: "jpy"})
	if err != nil || budget.CurrencyCode != "JPY" || budget.AmountMinor != 2000 {
		t.Errorf("PutBudget with a currency = %+v, %v, want JPY", budget, err)
	}

	list, err := f.service.ListBudgets(ctx, f.workspaceID)
	if err != nil || len(list) != 1 || list[0].CurrencyCode != "JPY" {
		t.Errorf("ListBudgets = %+v, %v, want one budget in JPY", list, err)
	}

	_, err = f.service.PutBudget(ctx, f.workspaceID, food, finance.BudgetInput{AmountMinor: 1, CurrencyCode: "RUPEES"})
	wantKind(t, "bad budget currency", err, finance.KindInvalid)

	// The report counts the workspace's currency by default, and the account in another currency
	// only when asked.
	on := date(2026, time.December, 3)
	f.mustCreate(t, finance.TransactionInput{Kind: finance.Expense, AmountMinor: 100, OccurredOn: on, AccountID: bank.ID})
	f.mustCreate(t, f.expense(500, on))

	query := finance.ReportQuery{From: on, To: on, Granularity: finance.ByDay}

	report, err := f.service.GetReport(ctx, f.workspaceID, query)
	if err != nil || report.CurrencyCode != "EUR" || report.Buckets[0].ExpenseMinor != 100 {
		t.Errorf("default report = %+v, %v, want EUR with 100 spent", report, err)
	}

	query.CurrencyCode = "INR"

	report, err = f.service.GetReport(ctx, f.workspaceID, query)
	if err != nil || report.CurrencyCode != "INR" || report.Buckets[0].ExpenseMinor != 500 {
		t.Errorf("INR report = %+v, %v, want INR with 500 spent", report, err)
	}
}
