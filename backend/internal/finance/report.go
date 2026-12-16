package finance

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/google/uuid"
)

// CategoryExpense is the expense of one category inside a report bucket.
type CategoryExpense struct {
	// CategoryID is the category, or nil for expenses without one.
	CategoryID *uuid.UUID

	// ExpenseMinor is the total spent in minor units.
	ExpenseMinor int64
}

// ReportBucket is the income and expense of one day or one month.
type ReportBucket struct {
	// Start is the day, or the first day of the month.
	Start time.Time

	// IncomeMinor is the total income in minor units.
	IncomeMinor int64

	// ExpenseMinor is the total expense in minor units.
	ExpenseMinor int64

	// ExpenseByCategory splits the expense by category, the largest first.
	ExpenseByCategory []CategoryExpense
}

// Report is the income and expense over a date range.
type Report struct {
	// CurrencyCode is the only currency counted.
	CurrencyCode string

	// Buckets has one entry for every day or month of the range, including the empty ones.
	Buckets []ReportBucket
}

// ReportQuery says what a report covers.
type ReportQuery struct {
	// From is the first date of the range.
	From time.Time

	// To is the last date of the range.
	To time.Time

	// Granularity is day or month.
	Granularity Granularity

	// CurrencyCode is the currency to count. Empty means the workspace's currency.
	CurrencyCode string

	// AccountID counts only transactions of this account, when set.
	AccountID *uuid.UUID

	// TagID counts only transactions with this tag, when set.
	TagID *uuid.UUID
}

// reportRow is one total the database returns: a bucket, a kind and a category.
type reportRow struct {
	// start is the bucket's first date.
	start time.Time

	// kind is income or expense.
	kind TransactionKind

	// categoryID is the category of an expense, or nil.
	categoryID *uuid.UUID

	// totalMinor is the sum of the amounts.
	totalMinor int64
}

// GetReport totals the income and expense of the workspace over a range. Transfers are not
// counted, because they only move money between accounts. Only transactions in the requested
// currency are counted, since amounts in different currencies cannot be added. A total that does
// not fit a 64-bit integer is an error, never a wrapped number.
func (s *Service) GetReport(ctx context.Context, workspaceID uuid.UUID, query ReportQuery) (Report, error) {
	currencyCode, err := resolveCurrencyCode(ctx, s.pool, workspaceID, query.CurrencyCode)
	if err != nil {
		return Report{}, err
	}

	starts, err := bucketStarts(query.Granularity, query.From, query.To)
	if err != nil {
		return Report{}, err
	}

	rows, err := s.reportRows(ctx, workspaceID, query, currencyCode)
	if err != nil {
		return Report{}, err
	}

	buckets, err := fillBuckets(starts, rows)
	if err != nil {
		return Report{}, err
	}

	return Report{CurrencyCode: currencyCode, Buckets: buckets}, nil
}

// reportRows reads the totals of the report from the database, one per bucket, kind and category.
func (s *Service) reportRows(ctx context.Context, workspaceID uuid.UUID, query ReportQuery, currencyCode string) ([]reportRow, error) {
	bucketExpression := "t.occurred_on"
	if query.Granularity == ByMonth {
		bucketExpression = "date_trunc('month', t.occurred_on::timestamp)::date"
	}

	// The join does not look at the account's deleted_at, as the transaction reads do not: a live
	// transaction never uses a deleted account, because an account in use cannot be deleted, and
	// the join is only there for the account's currency.
	//
	// The expression is one of two constants above, never user input.
	rows, err := s.pool.Query(ctx,
		`SELECT `+bucketExpression+` AS bucket, t.kind::text, t.category_id, sum(t.amount_minor)::bigint
		FROM transactions AS t
		INNER JOIN accounts AS a ON a.id = t.account_id
		WHERE t.workspace_id = $1 AND t.deleted_at IS NULL
			AND t.kind IN ('expense', 'income')
			AND t.occurred_on BETWEEN $2 AND $3
			AND a.currency_code = $4
			AND ($5::uuid IS NULL OR t.account_id = $5)
			AND ($6::uuid IS NULL OR EXISTS (
				SELECT 1 FROM transaction_tags AS f
				WHERE f.transaction_id = t.id AND f.tag_id = $6 AND f.deleted_at IS NULL
			))
		GROUP BY bucket, t.kind, t.category_id`,
		workspaceID, dateOnly(query.From), dateOnly(query.To), currencyCode, query.AccountID, query.TagID,
	)
	if err != nil {
		return nil, fmt.Errorf("total the transactions: %w", err)
	}
	defer rows.Close()

	var totals []reportRow

	for rows.Next() {
		var total reportRow

		err = rows.Scan(&total.start, &total.kind, &total.categoryID, &total.totalMinor)
		if err != nil {
			return nil, fmt.Errorf("read a report total: %w", err)
		}

		totals = append(totals, total)
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("total the transactions: %w", err)
	}

	return totals, nil
}

// addMinor returns a + b for two amounts that are not negative, or an error when the sum does not
// fit an int64.
func addMinor(a, b int64) (int64, error) {
	if b > math.MaxInt64-a {
		return 0, errors.New("a report total is too large to add up")
	}

	return a + b, nil
}

// fillBuckets makes one bucket for every start and puts the totals in them. A start with no
// total stays an empty bucket.
func fillBuckets(starts []time.Time, totals []reportRow) ([]ReportBucket, error) {
	buckets := make([]ReportBucket, len(starts))
	indexByStart := make(map[time.Time]int, len(starts))

	for i, start := range starts {
		buckets[i] = ReportBucket{Start: start, ExpenseByCategory: []CategoryExpense{}}
		indexByStart[start] = i
	}

	for _, total := range totals {
		i, ok := indexByStart[dateOnly(total.start)]
		if !ok {
			continue
		}

		if total.kind == Income {
			sum, err := addMinor(buckets[i].IncomeMinor, total.totalMinor)
			if err != nil {
				return nil, err
			}

			buckets[i].IncomeMinor = sum

			continue
		}

		sum, err := addMinor(buckets[i].ExpenseMinor, total.totalMinor)
		if err != nil {
			return nil, err
		}

		buckets[i].ExpenseMinor = sum
		buckets[i].ExpenseByCategory = append(buckets[i].ExpenseByCategory,
			CategoryExpense{CategoryID: total.categoryID, ExpenseMinor: total.totalMinor})
	}

	for i := range buckets {
		sortCategoryExpenses(buckets[i].ExpenseByCategory)
	}

	return buckets, nil
}

// sortCategoryExpenses puts the largest expense first. Ties and the uncategorized entry go in a
// fixed order, so the same data always gives the same answer.
func sortCategoryExpenses(expenses []CategoryExpense) {
	slices.SortFunc(expenses, func(a, b CategoryExpense) int {
		byAmount := cmp.Compare(b.ExpenseMinor, a.ExpenseMinor)
		if byAmount != 0 {
			return byAmount
		}

		return cmp.Compare(categoryKey(a.CategoryID), categoryKey(b.CategoryID))
	})
}

// categoryKey returns text that orders categories, with no category last.
func categoryKey(id *uuid.UUID) string {
	if id == nil {
		return "~"
	}

	return id.String()
}
