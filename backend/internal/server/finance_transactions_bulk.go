package server

import (
	"context"

	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
	"github.com/chetansinghsajwan/odyssey/backend/internal/finance"
)

// toBulkTransactionChanges converts the API's BulkTransactionChanges to the service's. A field
// the client left out takes its empty value.
func toBulkTransactionChanges(body api.BulkTransactionChanges) finance.BulkTransactionChanges {
	changes := finance.BulkTransactionChanges{
		CategoryID: body.CategoryId,
		AccountID:  body.AccountId,
		ProjectID:  body.ProjectId,
	}

	if body.ClearCategory != nil {
		changes.ClearCategory = *body.ClearCategory
	}

	if body.ClearProject != nil {
		changes.ClearProject = *body.ClearProject
	}

	if body.AddTagIds != nil {
		changes.AddTagIDs = *body.AddTagIds
	}

	if body.RemoveTagIds != nil {
		changes.RemoveTagIDs = *body.RemoveTagIds
	}

	return changes
}

// BulkUpdateTransactions changes the same fields on many transactions, all or nothing.
func (s Server) BulkUpdateTransactions(ctx context.Context, request api.BulkUpdateTransactionsRequestObject) (api.BulkUpdateTransactionsResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	list, err := s.Finance.BulkUpdateTransactions(ctx, request.WorkspaceId, request.Body.Ids, toBulkTransactionChanges(request.Body.Changes))
	if err != nil {
		return nil, err
	}

	response := make(api.BulkUpdateTransactions200JSONResponse, len(list))
	for i, transaction := range list {
		response[i] = toAPITransaction(transaction)
	}

	return response, nil
}

// BulkDeleteTransactions removes many transactions with their receipts, all or nothing.
func (s Server) BulkDeleteTransactions(ctx context.Context, request api.BulkDeleteTransactionsRequestObject) (api.BulkDeleteTransactionsResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	err = s.Finance.BulkDeleteTransactions(ctx, request.WorkspaceId, request.Body.Ids)
	if err != nil {
		return nil, err
	}

	return api.BulkDeleteTransactions204Response{}, nil
}
