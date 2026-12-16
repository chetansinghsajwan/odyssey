package server

import (
	"context"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/chetansinghsajwan/odyssey/backend/internal/api"
	"github.com/chetansinghsajwan/odyssey/backend/internal/finance"
)

// toAPIRule converts a recurring rule to the API's RecurringRule.
func toAPIRule(rule finance.RecurringRule) api.RecurringRule {
	return api.RecurringRule{
		Id:           rule.ID,
		Kind:         api.TransactionKind(rule.Kind),
		AmountMinor:  rule.AmountMinor,
		CurrencyCode: rule.CurrencyCode,
		AccountId:    rule.AccountID,
		ToAccountId:  rule.ToAccountID,
		CategoryId:   rule.CategoryID,
		Payee:        rule.Payee,
		Note:         rule.Note,
		TagIds:       rule.TagIDs,
		Frequency:    api.Frequency(rule.Frequency),
		NextDueOn:    openapi_types.Date{Time: rule.NextDueOn},
	}
}

// ListRecurringRules returns the recurring rules of a workspace, the next due first.
func (s Server) ListRecurringRules(ctx context.Context, request api.ListRecurringRulesRequestObject) (api.ListRecurringRulesResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	list, err := s.Finance.ListRecurringRules(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	response := make(api.ListRecurringRules200JSONResponse, len(list))
	for i, rule := range list {
		response[i] = toAPIRule(rule)
	}

	return response, nil
}

// DeleteRecurringRule stops a recurring rule. Transactions already made from it stay.
func (s Server) DeleteRecurringRule(ctx context.Context, request api.DeleteRecurringRuleRequestObject) (api.DeleteRecurringRuleResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	err = s.Finance.DeleteRecurringRule(ctx, request.WorkspaceId, request.RuleId)
	if err != nil {
		return nil, err
	}

	return api.DeleteRecurringRule204Response{}, nil
}

// ConfirmRecurringRule turns the next due occurrence of a rule into a transaction. The body is
// optional: without it the transaction has the rule's date and amount.
func (s Server) ConfirmRecurringRule(ctx context.Context, request api.ConfirmRecurringRuleRequestObject) (api.ConfirmRecurringRuleResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	var in finance.ConfirmInput

	if request.Body != nil {
		in.AmountMinor = request.Body.AmountMinor

		if request.Body.OccurredOn != nil {
			in.OccurredOn = &request.Body.OccurredOn.Time
		}

		if request.Body.ExpectedDueOn != nil {
			in.ExpectedDueOn = &request.Body.ExpectedDueOn.Time
		}
	}

	transaction, err := s.Finance.ConfirmRecurringRule(ctx, request.WorkspaceId, request.RuleId, in)
	if err != nil {
		return nil, err
	}

	return api.ConfirmRecurringRule201JSONResponse(toAPITransaction(transaction)), nil
}

// SkipRecurringRule moves a rule past its next due occurrence without making a transaction. The
// body is optional: with expectedDueOn the skip fails with 409 when the rule is due on another
// date.
func (s Server) SkipRecurringRule(ctx context.Context, request api.SkipRecurringRuleRequestObject) (api.SkipRecurringRuleResponseObject, error) {
	err := s.authorize(ctx, request.WorkspaceId)
	if err != nil {
		return nil, err
	}

	var expectedDueOn *time.Time

	if request.Body != nil && request.Body.ExpectedDueOn != nil {
		expectedDueOn = &request.Body.ExpectedDueOn.Time
	}

	rule, err := s.Finance.SkipRecurringRule(ctx, request.WorkspaceId, request.RuleId, expectedDueOn)
	if err != nil {
		return nil, err
	}

	return api.SkipRecurringRule200JSONResponse(toAPIRule(rule)), nil
}
