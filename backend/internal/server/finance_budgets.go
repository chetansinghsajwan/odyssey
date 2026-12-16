package server

import (
	"context"

	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
	"github.com/chetansinghsajwan/odyssey/backend/internal/finance"
)

// toAPIBudget converts a budget to the API's Budget.
func toAPIBudget(budget finance.Budget) api.Budget {
	return api.Budget{
		CategoryId:   budget.CategoryID,
		AmountMinor:  budget.AmountMinor,
		CurrencyCode: budget.CurrencyCode,
	}
}

// ListBudgets returns the monthly budgets of a workspace.
func (s Server) ListBudgets(ctx context.Context, request api.ListBudgetsRequestObject) (api.ListBudgetsResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	list, err := s.Finance.ListBudgets(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	response := make(api.ListBudgets200JSONResponse, len(list))
	for i, budget := range list {
		response[i] = toAPIBudget(budget)
	}

	return response, nil
}

// PutBudget sets the monthly budget of a category, adding it or replacing it.
func (s Server) PutBudget(ctx context.Context, request api.PutBudgetRequestObject) (api.PutBudgetResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	in := finance.BudgetInput{AmountMinor: request.Body.AmountMinor}

	if request.Body.CurrencyCode != nil {
		in.CurrencyCode = *request.Body.CurrencyCode
	}

	budget, err := s.Finance.PutBudget(ctx, request.WorkspaceId, request.CategoryId, in)
	if err != nil {
		return nil, err
	}

	return api.PutBudget200JSONResponse(toAPIBudget(budget)), nil
}

// DeleteBudget removes the monthly budget of a category.
func (s Server) DeleteBudget(ctx context.Context, request api.DeleteBudgetRequestObject) (api.DeleteBudgetResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	err = s.Finance.DeleteBudget(ctx, request.WorkspaceId, request.CategoryId)
	if err != nil {
		return nil, err
	}

	return api.DeleteBudget204Response{}, nil
}
