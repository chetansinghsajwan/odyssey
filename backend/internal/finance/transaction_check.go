package finance

import (
	"context"
	"fmt"
	"strings"

	"github.com/chetansinghsajwan/odyssey/backend/internal/dbx"

	"github.com/google/uuid"
)

// checkTransactionInput checks a transaction, or the first occurrence of a recurring one, against
// the rules that need the database, and returns it with the text trimmed. The accounts, category,
// project and tags must belong to the workspace. A transfer needs a second, different account in the
// same currency and has no category; no other kind has a second account. It runs inside the
// database transaction that writes the row: the accounts it names stay locked until that
// transaction ends, so none can be deleted or change currency in between.
func checkTransactionInput(ctx context.Context, q dbx.Querier, workspaceID uuid.UUID, in TransactionInput) (TransactionInput, error) {
	in, err := checkTransactionFields(in)
	if err != nil {
		return in, err
	}

	err = checkTransactionShape(in)
	if err != nil {
		return in, err
	}

	currencies, err := lockAccounts(ctx, q, workspaceID, transactionAccountIDs(in))
	if err != nil {
		return in, err
	}

	err = checkTransactionCurrencies(in, currencies)
	if err != nil {
		return in, err
	}

	err = checkCategory(ctx, q, workspaceID, in.CategoryID)
	if err != nil {
		return in, err
	}

	err = checkProject(ctx, q, workspaceID, in.ProjectID)
	if err != nil {
		return in, err
	}

	return in, checkTags(ctx, q, workspaceID, in.TagIDs)
}

// checkTransactionFields checks the fields that need no database and returns the input with the
// text trimmed and the date cut to a calendar date.
func checkTransactionFields(in TransactionInput) (TransactionInput, error) {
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

	err = checkLength("payee", in.Payee, maxPayeeLength)
	if err != nil {
		return in, err
	}

	err = checkLength("note", in.Note, maxNoteLength)
	if err != nil {
		return in, err
	}

	return in, checkTagCount(in.TagIDs)
}

// checkTagCount checks that a list of tags is not longer than a transaction may carry.
func checkTagCount(tagIDs []uuid.UUID) error {
	if len(tagIDs) > maxTagIDs {
		return invalid("A transaction can have at most %d tags.", maxTagIDs)
	}

	return nil
}

// checkTransactionShape checks how the accounts and category of a transaction fit its kind,
// without the database.
func checkTransactionShape(in TransactionInput) error {
	if in.Kind != Transfer {
		if in.ToAccountID != nil {
			return invalid("Only a transfer has a target account.")
		}

		return nil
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

	return nil
}

// checkTransactionCurrencies checks that a transfer has both accounts in one currency. The map
// holds the currency of each account the input names.
func checkTransactionCurrencies(in TransactionInput, currencies map[uuid.UUID]string) error {
	if in.Kind != Transfer {
		return nil
	}

	from, to := currencies[in.AccountID], currencies[*in.ToAccountID]
	if from != to {
		return invalid("A transfer needs both accounts in the same currency, but they use %s and %s.", from, to)
	}

	return nil
}

// transactionAccountIDs returns the account of a transaction and, for a transfer, its target.
func transactionAccountIDs(in TransactionInput) []uuid.UUID {
	ids := []uuid.UUID{in.AccountID}
	if in.ToAccountID != nil {
		ids = append(ids, *in.ToAccountID)
	}

	return ids
}

// lockAccounts locks the rows of the accounts against a delete or a currency change until the
// database transaction ends, and returns the currency of each. It returns an invalid error when
// one is not a live account of the workspace. The rows are locked in ID order, and a share lock
// never blocks another share lock, so two writers do not wait for each other.
func lockAccounts(ctx context.Context, q dbx.Querier, workspaceID uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	rows, err := q.Query(ctx,
		`SELECT id, currency_code FROM accounts
		WHERE workspace_id = $1 AND deleted_at IS NULL AND id = ANY($2::uuid[])
		ORDER BY id FOR SHARE`,
		workspaceID, dbx.UUIDStrings(ids),
	)
	if err != nil {
		return nil, fmt.Errorf("lock the accounts: %w", err)
	}
	defer rows.Close()

	currencies := make(map[uuid.UUID]string, len(ids))

	for rows.Next() {
		var (
			id           uuid.UUID
			currencyCode string
		)

		err = rows.Scan(&id, &currencyCode)
		if err != nil {
			return nil, fmt.Errorf("read a locked account: %w", err)
		}

		currencies[id] = currencyCode
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("lock the accounts: %w", err)
	}

	for _, id := range ids {
		if _, found := currencies[id]; !found {
			return nil, invalid("The account does not exist in this workspace.")
		}
	}

	return currencies, nil
}
