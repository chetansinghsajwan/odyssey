package server

import (
	"context"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
	"github.com/chetansinghsajwan/odyssey/backend/internal/finance"
)

// toAPIReport converts a report to the API's FinanceReport.
func toAPIReport(report finance.Report) api.FinanceReport {
	buckets := make([]api.ReportBucket, len(report.Buckets))

	for i, bucket := range report.Buckets {
		byCategory := make([]api.CategoryExpense, len(bucket.ExpenseByCategory))
		for j, expense := range bucket.ExpenseByCategory {
			byCategory[j] = api.CategoryExpense{CategoryId: expense.CategoryID, ExpenseMinor: expense.ExpenseMinor}
		}

		buckets[i] = api.ReportBucket{
			Start:             openapi_types.Date{Time: bucket.Start},
			IncomeMinor:       bucket.IncomeMinor,
			ExpenseMinor:      bucket.ExpenseMinor,
			ExpenseByCategory: byCategory,
		}
	}

	return api.FinanceReport{CurrencyCode: report.CurrencyCode, Buckets: buckets}
}

// GetFinanceReport totals income and expenses over a date range, in buckets of a day or a month.
func (s Server) GetFinanceReport(ctx context.Context, request api.GetFinanceReportRequestObject) (api.GetFinanceReportResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	params := request.Params

	query := finance.ReportQuery{
		From:        params.From.Time,
		To:          params.To.Time,
		Granularity: finance.Granularity(params.Granularity),
		AccountID:   params.AccountId,
		TagID:       params.TagId,
	}

	if params.CurrencyCode != nil {
		query.CurrencyCode = *params.CurrencyCode
	}

	report, err := s.Finance.GetReport(ctx, request.WorkspaceId, query)
	if err != nil {
		return nil, err
	}

	return api.GetFinanceReport200JSONResponse(toAPIReport(report)), nil
}
