package finance_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/odyssey/backend/internal/finance"
)

// reportFixture adds the transactions the report tests read:
//
//	1 Dec  expense  30000 Food, Cash
//	1 Dec  expense  20000 Food, Cash, tagged
//	1 Dec  expense   5000 no category, Cash
//	3 Dec  income  900000 Income, Cash
//	3 Dec  transfer 40000 Cash to Bank (never counted)
//	5 Dec  expense  70000 Transport, Bank
//	2 Jan  expense  10000 Food, Cash
//	1 Dec  expense  99900 USD account (other currency)
func reportFixture(t *testing.T) (fixture, finance.Account, uuid.UUID) {
	t.Helper()

	f := newFixture(t)
	ctx := context.Background()
	bank := f.mustAddAccount(t, "Bank", "")
	usd := f.mustAddAccount(t, "Dollars", "USD")
	food, transport, salary := f.categories["Food and drink"].ID, f.categories["Transport"].ID, f.categories["Income"].ID

	tag, err := f.tasks.CreateTag(ctx, f.workspaceID, "shared")
	if err != nil {
		t.Fatal(err)
	}

	add := func(kind finance.TransactionKind, amount int64, on time.Time, account uuid.UUID, category *uuid.UUID, tags ...uuid.UUID) {
		f.mustCreate(t, finance.TransactionInput{
			Kind: kind, AmountMinor: amount, OccurredOn: on, AccountID: account, CategoryID: category, TagIDs: tags,
		})
	}

	add(finance.Expense, 30000, date(2026, time.December, 1), f.cash.ID, &food)
	add(finance.Expense, 20000, date(2026, time.December, 1), f.cash.ID, &food, tag.ID)
	add(finance.Expense, 5000, date(2026, time.December, 1), f.cash.ID, nil)
	add(finance.Income, 900000, date(2026, time.December, 3), f.cash.ID, &salary)
	f.mustCreate(t, finance.TransactionInput{
		Kind: finance.Transfer, AmountMinor: 40000, OccurredOn: date(2026, time.December, 3), AccountID: f.cash.ID, ToAccountID: &bank.ID,
	})
	add(finance.Expense, 70000, date(2026, time.December, 5), bank.ID, &transport)
	add(finance.Expense, 10000, date(2027, time.January, 2), f.cash.ID, &food)
	add(finance.Expense, 99900, date(2026, time.December, 1), usd.ID, nil)

	return f, bank, tag.ID
}

// TestReportByDay checks the day buckets, including empty days, and that transfers and other
// currencies are left out.
func TestReportByDay(t *testing.T) {
	f, _, _ := reportFixture(t)

	report, err := f.service.GetReport(context.Background(), f.workspaceID, finance.ReportQuery{
		From: date(2026, time.December, 1), To: date(2026, time.December, 5), Granularity: finance.ByDay,
	})
	if err != nil {
		t.Fatalf("GetReport: %v", err)
	}

	if report.CurrencyCode != "INR" || len(report.Buckets) != 5 {
		t.Fatalf("report = %s with %d buckets, want INR with 5", report.CurrencyCode, len(report.Buckets))
	}

	type totals struct{ income, expense int64 }

	want := []totals{{0, 55000}, {0, 0}, {900000, 0}, {0, 0}, {0, 70000}}

	for i, bucket := range report.Buckets {
		wantStart := date(2026, time.December, 1+i)
		if !bucket.Start.Equal(wantStart) || bucket.IncomeMinor != want[i].income || bucket.ExpenseMinor != want[i].expense {
			t.Errorf("bucket %d = %s income %d expense %d, want %s income %d expense %d",
				i, bucket.Start.Format("2006-01-02"), bucket.IncomeMinor, bucket.ExpenseMinor,
				wantStart.Format("2006-01-02"), want[i].income, want[i].expense)
		}

		if bucket.ExpenseByCategory == nil {
			t.Errorf("bucket %d has a nil category list, want an empty one", i)
		}
	}

	first := report.Buckets[0].ExpenseByCategory
	food := f.categories["Food and drink"].ID

	if len(first) != 2 || first[0].CategoryID == nil || *first[0].CategoryID != food || first[0].ExpenseMinor != 50000 ||
		first[1].CategoryID != nil || first[1].ExpenseMinor != 5000 {
		t.Errorf("first day by category = %+v, want Food 50000 then uncategorized 5000", first)
	}
}

// TestReportByMonth checks that months are keyed by their first day and empty months are kept.
func TestReportByMonth(t *testing.T) {
	f, _, _ := reportFixture(t)

	report, err := f.service.GetReport(context.Background(), f.workspaceID, finance.ReportQuery{
		From: date(2026, time.November, 15), To: date(2027, time.February, 20), Granularity: finance.ByMonth,
	})
	if err != nil {
		t.Fatalf("GetReport: %v", err)
	}

	if len(report.Buckets) != 4 {
		t.Fatalf("got %d buckets, want 4 (November to February)", len(report.Buckets))
	}

	want := []struct {
		start                  time.Time
		income, expense, count int64
	}{
		{date(2026, time.November, 1), 0, 0, 0},
		{date(2026, time.December, 1), 900000, 125000, 3},
		{date(2027, time.January, 1), 0, 10000, 1},
		{date(2027, time.February, 1), 0, 0, 0},
	}

	for i, w := range want {
		bucket := report.Buckets[i]
		if !bucket.Start.Equal(w.start) || bucket.IncomeMinor != w.income || bucket.ExpenseMinor != w.expense ||
			int64(len(bucket.ExpenseByCategory)) != w.count {
			t.Errorf("bucket %d = %+v, want %+v", i, bucket, w)
		}
	}
}

// TestReportFilters checks the currency, account and tag filters.
func TestReportFilters(t *testing.T) {
	f, bank, tag := reportFixture(t)
	ctx := context.Background()

	base := finance.ReportQuery{From: date(2026, time.December, 1), To: date(2026, time.December, 31), Granularity: finance.ByMonth}

	cases := []struct {
		name         string
		change       func(q *finance.ReportQuery)
		wantCurrency string
		wantIncome   int64
		wantExpense  int64
	}{
		{"currency", func(q *finance.ReportQuery) { q.CurrencyCode = "usd" }, "USD", 0, 99900},
		{"account", func(q *finance.ReportQuery) { q.AccountID = &bank.ID }, "INR", 0, 70000},
		{"tag", func(q *finance.ReportQuery) { q.TagID = &tag }, "INR", 0, 20000},
		{"default", func(q *finance.ReportQuery) {}, "INR", 900000, 125000},
	}

	for _, c := range cases {
		query := base
		c.change(&query)

		report, err := f.service.GetReport(ctx, f.workspaceID, query)
		if err != nil || len(report.Buckets) != 1 {
			t.Errorf("%s: %+v, %v", c.name, report, err)

			continue
		}

		bucket := report.Buckets[0]
		if report.CurrencyCode != c.wantCurrency || bucket.IncomeMinor != c.wantIncome || bucket.ExpenseMinor != c.wantExpense {
			t.Errorf("%s: %s income %d expense %d, want %s income %d expense %d", c.name,
				report.CurrencyCode, bucket.IncomeMinor, bucket.ExpenseMinor, c.wantCurrency, c.wantIncome, c.wantExpense)
		}
	}
}

// TestReportRejects checks the range limits, a backwards range and a bad currency.
func TestReportRejects(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	start := date(2026, time.January, 1)

	cases := []struct {
		name  string
		query finance.ReportQuery
	}{
		{"367 days", finance.ReportQuery{From: start, To: start.AddDate(0, 0, 366), Granularity: finance.ByDay}},
		{"61 months", finance.ReportQuery{From: start, To: start.AddDate(0, 60, 0), Granularity: finance.ByMonth}},
		{"backwards", finance.ReportQuery{From: start, To: start.AddDate(0, 0, -1), Granularity: finance.ByDay}},
		{"granularity", finance.ReportQuery{From: start, To: start, Granularity: "week"}},
		{"currency", finance.ReportQuery{From: start, To: start, Granularity: finance.ByDay, CurrencyCode: "1"}},
	}

	for _, c := range cases {
		_, err := f.service.GetReport(ctx, f.workspaceID, c.query)
		wantKind(t, c.name, err, finance.KindInvalid)
	}

	_, err := f.service.GetReport(ctx, f.workspaceID, finance.ReportQuery{
		From: start, To: start.AddDate(0, 0, 365), Granularity: finance.ByDay,
	})
	if err != nil {
		t.Errorf("366 days: err = %v, want none", err)
	}
}
