package server

import (
	"context"

	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
	"github.com/chetansinghsajwan/odyssey/backend/internal/finance"
)

// toAPIAccount converts an account to the API's Account.
func toAPIAccount(account finance.Account) api.Account {
	return api.Account{
		Id:           account.ID,
		Name:         account.Name,
		Kind:         api.AccountKind(account.Kind),
		CurrencyCode: account.CurrencyCode,
	}
}

// toAccountInput converts the API's AccountInput to the service's. A currency the client left out
// is empty, which the service reads as the workspace's currency.
func toAccountInput(body *api.AccountInput) finance.AccountInput {
	in := finance.AccountInput{Name: body.Name, Kind: finance.AccountKind(body.Kind)}

	if body.CurrencyCode != nil {
		in.CurrencyCode = *body.CurrencyCode
	}

	return in
}

// ListAccounts returns the accounts of a workspace.
func (s Server) ListAccounts(ctx context.Context, request api.ListAccountsRequestObject) (api.ListAccountsResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	list, err := s.Finance.ListAccounts(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	response := make(api.ListAccounts200JSONResponse, len(list))
	for i, account := range list {
		response[i] = toAPIAccount(account)
	}

	return response, nil
}

// CreateAccount adds an account to a workspace.
func (s Server) CreateAccount(ctx context.Context, request api.CreateAccountRequestObject) (api.CreateAccountResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	account, err := s.Finance.CreateAccount(ctx, request.WorkspaceId, toAccountInput(request.Body))
	if err != nil {
		return nil, err
	}

	return api.CreateAccount201JSONResponse(toAPIAccount(account)), nil
}

// UpdateAccount replaces all of an account's fields.
func (s Server) UpdateAccount(ctx context.Context, request api.UpdateAccountRequestObject) (api.UpdateAccountResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	account, err := s.Finance.UpdateAccount(ctx, request.WorkspaceId, request.AccountId, toAccountInput(request.Body))
	if err != nil {
		return nil, err
	}

	return api.UpdateAccount200JSONResponse(toAPIAccount(account)), nil
}

// DeleteAccount removes an account that nothing uses.
func (s Server) DeleteAccount(ctx context.Context, request api.DeleteAccountRequestObject) (api.DeleteAccountResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	err = s.Finance.DeleteAccount(ctx, request.WorkspaceId, request.AccountId)
	if err != nil {
		return nil, err
	}

	return api.DeleteAccount204Response{}, nil
}
