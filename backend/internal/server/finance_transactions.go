package server

import (
	"context"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
	"github.com/chetansinghsajwan/odyssey/backend/internal/finance"
)

// toAPITransaction converts a transaction to the API's Transaction.
func toAPITransaction(transaction finance.Transaction) api.Transaction {
	response := api.Transaction{
		Id:              transaction.ID,
		Kind:            api.TransactionKind(transaction.Kind),
		AmountMinor:     transaction.AmountMinor,
		CurrencyCode:    transaction.CurrencyCode,
		OccurredOn:      openapi_types.Date{Time: transaction.OccurredOn},
		AccountId:       transaction.AccountID,
		ToAccountId:     transaction.ToAccountID,
		CategoryId:      transaction.CategoryID,
		ProjectId:       transaction.ProjectID,
		Payee:           transaction.Payee,
		Note:            transaction.Note,
		TagIds:          transaction.TagIDs,
		RecurringRuleId: transaction.RecurringRuleID,
		CreatedAt:       transaction.CreatedAt,
		UpdatedAt:       transaction.UpdatedAt,
	}

	if transaction.Receipt != nil {
		response.Receipt = &api.Receipt{
			FileName:    transaction.Receipt.FileName,
			ContentType: transaction.Receipt.ContentType,
			SizeBytes:   transaction.Receipt.SizeBytes,
		}
	}

	return response
}

// toTransactionInput converts the API's TransactionInput to the service's. A field the client left
// out takes its empty value.
func toTransactionInput(body *api.TransactionInput) finance.TransactionInput {
	in := finance.TransactionInput{
		Kind:        finance.TransactionKind(body.Kind),
		AmountMinor: body.AmountMinor,
		OccurredOn:  body.OccurredOn.Time,
		AccountID:   body.AccountId,
		ToAccountID: body.ToAccountId,
		CategoryID:  body.CategoryId,
		ProjectID:   body.ProjectId,

		ExpectedUpdatedAt: body.ExpectedUpdatedAt,
	}

	if body.Payee != nil {
		in.Payee = *body.Payee
	}

	if body.Note != nil {
		in.Note = *body.Note
	}

	if body.TagIds != nil {
		in.TagIDs = *body.TagIds
	}

	if body.Repeat != nil {
		in.Repeat = finance.Frequency(*body.Repeat)
	}

	return in
}

// toTransactionFilter converts the query parameters of the list to the service's filter.
func toTransactionFilter(params api.ListTransactionsParams) finance.TransactionFilter {
	filter := finance.TransactionFilter{
		From:       params.From.Time,
		To:         params.To.Time,
		AccountID:  params.AccountId,
		CategoryID: params.CategoryId,
		ProjectID:  params.ProjectId,
		TagID:      params.TagId,
	}

	if params.Kind != nil {
		filter.Kind = finance.TransactionKind(*params.Kind)
	}

	if params.Search != nil {
		filter.Search = *params.Search
	}

	return filter
}

// ListTransactions returns the transactions of a workspace that match the filters.
func (s Server) ListTransactions(ctx context.Context, request api.ListTransactionsRequestObject) (api.ListTransactionsResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	list, err := s.Finance.ListTransactions(ctx, request.WorkspaceId, toTransactionFilter(request.Params))
	if err != nil {
		return nil, err
	}

	response := make(api.ListTransactions200JSONResponse, len(list))
	for i, transaction := range list {
		response[i] = toAPITransaction(transaction)
	}

	return response, nil
}

// CreateTransaction adds a transaction, and a recurring rule when it repeats.
func (s Server) CreateTransaction(ctx context.Context, request api.CreateTransactionRequestObject) (api.CreateTransactionResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	transaction, err := s.Finance.CreateTransaction(ctx, request.WorkspaceId, toTransactionInput(request.Body))
	if err != nil {
		return nil, err
	}

	return api.CreateTransaction201JSONResponse(toAPITransaction(transaction)), nil
}

// GetTransaction returns one transaction.
func (s Server) GetTransaction(ctx context.Context, request api.GetTransactionRequestObject) (api.GetTransactionResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	transaction, err := s.Finance.GetTransaction(ctx, request.WorkspaceId, request.TransactionId)
	if err != nil {
		return nil, err
	}

	return api.GetTransaction200JSONResponse(toAPITransaction(transaction)), nil
}

// UpdateTransaction replaces all of a transaction's fields.
func (s Server) UpdateTransaction(ctx context.Context, request api.UpdateTransactionRequestObject) (api.UpdateTransactionResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	transaction, err := s.Finance.UpdateTransaction(ctx, request.WorkspaceId, request.TransactionId, toTransactionInput(request.Body))
	if err != nil {
		return nil, err
	}

	return api.UpdateTransaction200JSONResponse(toAPITransaction(transaction)), nil
}

// DeleteTransaction removes a transaction and its receipt.
func (s Server) DeleteTransaction(ctx context.Context, request api.DeleteTransactionRequestObject) (api.DeleteTransactionResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	err = s.Finance.DeleteTransaction(ctx, request.WorkspaceId, request.TransactionId)
	if err != nil {
		return nil, err
	}

	return api.DeleteTransaction204Response{}, nil
}
