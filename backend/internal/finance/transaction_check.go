package finance

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

// checkTransactionInput checks a transaction, or the first occurrence of a recurring one, against
// the rules that need the database, and returns it with the text trimmed. The accounts, category
// and tags must belong to the workspace. A transfer needs a second, different account in the
// same currency and has no category; no other kind has a second account.
func (s *Service) checkTransactionInput(ctx context.Context, workspaceID uuid.UUID, in TransactionInput) (TransactionInput, error) {
	in.Payee = strings.TrimSpace(in.Payee)
	in.Note = strings.TrimSpace(in.Note)
	in.OccurredOn = dateOnly(in.OccurredOn)

	if !in.Kind.valid() {
		return in, invalid("The kind must be expense, income or transfer.")
	}

	err := checkAmount(in.AmountMinor)
	if err != nil {
		return in, err
	}

	if in.Repeat != "" && !in.Repeat.valid() {
		return in, invalid("The repeat must be weekly, monthly or yearly.")
	}

	err = s.checkAccounts(ctx, workspaceID, in)
	if err != nil {
		return in, err
	}

	err = s.checkCategory(ctx, workspaceID, in.CategoryID)
	if err != nil {
		return in, err
	}

	return in, s.checkTags(ctx, workspaceID, in.TagIDs)
}

// checkAccounts checks the account of a transaction and, for a transfer, its target.
func (s *Service) checkAccounts(ctx context.Context, workspaceID uuid.UUID, in TransactionInput) error {
	if in.Kind != Transfer {
		if in.ToAccountID != nil {
			return invalid("Only a transfer has a target account.")
		}

		_, err := s.accountCurrency(ctx, workspaceID, in.AccountID)

		return err
	}

	if in.ToAccountID == nil {
		return invalid("A transfer needs a target account.")
	}

	if *in.ToAccountID == in.AccountID {
		return invalid("A transfer needs two different accounts.")
	}

	if in.CategoryID != nil {
		return invalid("A transfer has no category.")
	}

	from, err := s.accountCurrency(ctx, workspaceID, in.AccountID)
	if err != nil {
		return err
	}

	to, err := s.accountCurrency(ctx, workspaceID, *in.ToAccountID)
	if err != nil {
		return err
	}

	if from != to {
		return invalid("A transfer needs both accounts in the same currency, but they use %s and %s.", from, to)
	}

	return nil
}

// accountCurrency returns the currency of an account of the workspace, or an invalid error when
// the workspace has no such account.
func (s *Service) accountCurrency(ctx context.Context, workspaceID, accountID uuid.UUID) (string, error) {
	var currencyCode string

	err := s.pool.QueryRow(ctx,
		`SELECT currency_code FROM accounts
		WHERE id = $1 AND workspace_id = $2 AND deleted_at IS NULL`,
		accountID, workspaceID,
	).Scan(&currencyCode)
	if isNoRows(err) {
		return "", invalid("The account does not exist in this workspace.")
	}

	if err != nil {
		return "", fmt.Errorf("get the account: %w", err)
	}

	return currencyCode, nil
}
