package finance_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/odyssey/backend/internal/finance"
)

// repeating returns a monthly rent-like expense that repeats from the given date.
func (f fixture) repeating(on time.Time, frequency finance.Frequency) finance.TransactionInput {
	in := f.expense(1500000, on)
	in.Payee, in.Repeat = "Landlord", frequency

	return in
}

// TestCreateWithRepeatMakesARule checks the rule, its first due date and its link to the
// transaction.
func TestCreateWithRepeatMakesARule(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	tag, err := f.tasks.CreateTag(ctx, f.workspaceID, "home")
	if err != nil {
		t.Fatal(err)
	}

	housing := f.categories["Housing"].ID

	in := f.repeating(date(2027, time.January, 31), finance.Monthly)
	in.CategoryID, in.TagIDs = &housing, []uuid.UUID{tag.ID}

	created := f.mustCreate(t, in)
	if created.RecurringRuleID == nil {
		t.Fatal("transaction has no recurring rule ID")
	}

	rules, err := f.service.ListRecurringRules(ctx, f.workspaceID)
	if err != nil || len(rules) != 1 {
		t.Fatalf("ListRecurringRules = %d, %v, want 1", len(rules), err)
	}

	rule := rules[0]

	if rule.ID != *created.RecurringRuleID || rule.Frequency != finance.Monthly || rule.AmountMinor != 1500000 ||
		rule.Payee != "Landlord" || rule.CategoryID == nil || *rule.CategoryID != housing ||
		len(rule.TagIDs) != 1 || rule.CurrencyCode != "INR" {
		t.Errorf("rule = %+v", rule)
	}

	if !rule.NextDueOn.Equal(date(2027, time.February, 28)) {
		t.Errorf("first due date = %s, want 28 February 2027 (the first occurrence after 31 January)", rule.NextDueOn)
	}

	// A transaction without a repeat makes no rule, and an update does not make or change one.
	plain := f.mustCreate(t, f.expense(100, date(2027, time.January, 1)))
	if plain.RecurringRuleID != nil {
		t.Error("plain transaction has a rule")
	}

	update := f.repeating(date(2027, time.January, 31), finance.Weekly)

	updated, err := f.service.UpdateTransaction(ctx, f.workspaceID, created.ID, update)
	if err != nil || updated.RecurringRuleID == nil || *updated.RecurringRuleID != rule.ID {
		t.Errorf("update = %+v, %v, want the same rule link", updated, err)
	}

	rules, err = f.service.ListRecurringRules(ctx, f.workspaceID)
	if err != nil || len(rules) != 1 || rules[0].Frequency != finance.Monthly {
		t.Errorf("rules after update = %+v, %v, want the monthly rule untouched", rules, err)
	}
}

// TestConfirmClampsAtMonthEnd walks a monthly rule from 31 January and checks the dates stay on
// the original day: 28 February, 31 March, 30 April.
func TestConfirmClampsAtMonthEnd(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	tag, err := f.tasks.CreateTag(ctx, f.workspaceID, "home")
	if err != nil {
		t.Fatal(err)
	}

	in := f.repeating(date(2027, time.January, 31), finance.Monthly)
	in.TagIDs = []uuid.UUID{tag.ID}

	rule := *f.mustCreate(t, in).RecurringRuleID

	want := []time.Time{date(2027, time.February, 28), date(2027, time.March, 31), date(2027, time.April, 30)}

	for _, due := range want {
		confirmed, err := f.service.ConfirmRecurringRule(ctx, f.workspaceID, rule, finance.ConfirmInput{})
		if err != nil {
			t.Fatalf("ConfirmRecurringRule: %v", err)
		}

		if !confirmed.OccurredOn.Equal(due) || confirmed.AmountMinor != 1500000 || confirmed.Payee != "Landlord" ||
			confirmed.RecurringRuleID == nil || *confirmed.RecurringRuleID != rule || len(confirmed.TagIDs) != 1 {
			t.Errorf("confirmed = %+v, want the rule's values on %s", confirmed, due)
		}
	}

	rules, err := f.service.ListRecurringRules(ctx, f.workspaceID)
	if err != nil || len(rules) != 1 || !rules[0].NextDueOn.Equal(date(2027, time.May, 31)) {
		t.Fatalf("rules = %+v, %v, want next due 31 May 2027", rules, err)
	}

	list, err := f.service.ListTransactions(ctx, f.workspaceID, everything(finance.TransactionFilter{}))
	if err != nil || len(list) != 4 {
		t.Errorf("transactions = %d, %v, want the original and three confirmed", len(list), err)
	}
}

// TestConfirmOverrides checks the date and amount overrides, and that the schedule still follows
// the rule and not the override.
func TestConfirmOverrides(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	rule := *f.mustCreate(t, f.repeating(date(2027, time.March, 5), finance.Weekly)).RecurringRuleID

	on, amount := date(2027, time.March, 9), int64(1600000)

	confirmed, err := f.service.ConfirmRecurringRule(ctx, f.workspaceID, rule, finance.ConfirmInput{OccurredOn: &on, AmountMinor: &amount})
	if err != nil || !confirmed.OccurredOn.Equal(on) || confirmed.AmountMinor != amount {
		t.Fatalf("confirmed = %+v, %v, want 9 March and 1600000", confirmed, err)
	}

	rules, err := f.service.ListRecurringRules(ctx, f.workspaceID)
	if err != nil || !rules[0].NextDueOn.Equal(date(2027, time.March, 19)) || rules[0].AmountMinor != 1500000 {
		t.Errorf("rule after override = %+v, %v, want due 19 March and the old amount", rules, err)
	}

	zero := int64(0)

	_, err = f.service.ConfirmRecurringRule(ctx, f.workspaceID, rule, finance.ConfirmInput{AmountMinor: &zero})
	wantKind(t, "zero override", err, finance.KindInvalid)
}

// TestSkipAdvancesWithoutATransaction checks that skip moves the date and makes no transaction.
func TestSkipAdvancesWithoutATransaction(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	rule := *f.mustCreate(t, f.repeating(date(2027, time.January, 15), finance.Yearly)).RecurringRuleID

	skipped, err := f.service.SkipRecurringRule(ctx, f.workspaceID, rule, nil)
	if err != nil || !skipped.NextDueOn.Equal(date(2029, time.January, 15)) {
		t.Fatalf("SkipRecurringRule = %+v, %v, want due 15 January 2029", skipped, err)
	}

	list, err := f.service.ListTransactions(ctx, f.workspaceID, everything(finance.TransactionFilter{}))
	if err != nil || len(list) != 1 {
		t.Errorf("transactions = %d, %v, want only the original", len(list), err)
	}
}

// TestRuleDeleteKeepsTransactions checks that a stopped rule leaves its transactions, and that a
// stopped or foreign rule cannot be confirmed or skipped.
func TestRuleDeleteKeepsTransactions(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	created := f.mustCreate(t, f.repeating(date(2027, time.January, 15), finance.Monthly))
	rule := *created.RecurringRuleID

	err := f.service.DeleteRecurringRule(ctx, f.workspaceID, rule)
	if err != nil {
		t.Fatalf("DeleteRecurringRule: %v", err)
	}

	got, err := f.service.GetTransaction(ctx, f.workspaceID, created.ID)
	if err != nil || got.RecurringRuleID != nil {
		t.Errorf("transaction = %+v, %v, want it kept without a live rule link", got, err)
	}

	_, err = f.service.ConfirmRecurringRule(ctx, f.workspaceID, rule, finance.ConfirmInput{})
	wantKind(t, "confirm stopped", err, finance.KindNotFound)

	_, err = f.service.SkipRecurringRule(ctx, f.workspaceID, rule, nil)
	wantKind(t, "skip stopped", err, finance.KindNotFound)

	err = f.service.DeleteRecurringRule(ctx, f.workspaceID, rule)
	wantKind(t, "delete twice", err, finance.KindNotFound)

	other := newFixture(t)
	foreign := *other.mustCreate(t, other.repeating(date(2027, time.January, 15), finance.Monthly)).RecurringRuleID

	_, err = f.service.ConfirmRecurringRule(ctx, f.workspaceID, foreign, finance.ConfirmInput{})
	wantKind(t, "confirm foreign", err, finance.KindNotFound)

	_, err = f.service.SkipRecurringRule(ctx, f.workspaceID, foreign, nil)
	wantKind(t, "skip foreign", err, finance.KindNotFound)

	err = f.service.DeleteRecurringRule(ctx, f.workspaceID, foreign)
	wantKind(t, "delete foreign", err, finance.KindNotFound)
}

// TestRecurringTransfer checks that a transfer can repeat and keeps both accounts.
func TestRecurringTransfer(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	bank := f.mustAddAccount(t, "Savings", "")

	in := finance.TransactionInput{
		Kind: finance.Transfer, AmountMinor: 500000, OccurredOn: date(2027, time.January, 1),
		AccountID: f.cash.ID, ToAccountID: &bank.ID, Repeat: finance.Monthly,
	}
	rule := *f.mustCreate(t, in).RecurringRuleID

	confirmed, err := f.service.ConfirmRecurringRule(ctx, f.workspaceID, rule, finance.ConfirmInput{})
	if err != nil || confirmed.Kind != finance.Transfer || confirmed.ToAccountID == nil || *confirmed.ToAccountID != bank.ID {
		t.Errorf("confirmed = %+v, %v, want a transfer into Savings", confirmed, err)
	}
}
