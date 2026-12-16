package finance

import (
	"context"
	"errors"
	"fmt"

	"github.com/chetansinghsajwan/odyssey/backend/internal/dbx"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// maxBulkIDs is the most transactions one bulk request may name, so a single request stays a small
// database transaction. The API schema has the same limit.
const maxBulkIDs = 200

// BulkTransactionChanges are the fields a bulk update sets on every transaction it names. A field
// that is left out keeps each transaction's own value. The amount, date, payee, note and repeat
// of a transaction are never changed in bulk.
type BulkTransactionChanges struct {
	// CategoryID puts the transactions in this category. A transfer has no category, so it cannot
	// be set while a transfer is among the transactions. It cannot be combined with ClearCategory.
	CategoryID *uuid.UUID

	// ClearCategory removes the category. It does nothing to a transfer, which has none. It
	// cannot be combined with CategoryID.
	ClearCategory bool

	// ProjectID puts the transactions in this project. It cannot be combined with ClearProject.
	ProjectID *uuid.UUID

	// ClearProject removes the project. It cannot be combined with ProjectID.
	ClearProject bool

	// AccountID moves the transactions to this account. A transfer must keep two different
	// accounts of one currency.
	AccountID *uuid.UUID

	// AddTagIDs are tags to put on the transactions, next to the ones they have.
	AddTagIDs []uuid.UUID

	// RemoveTagIDs are tags to take off the transactions.
	RemoveTagIDs []uuid.UUID
}

// checkBulkIDs checks the IDs of a bulk request: there must be at least one, no more than
// maxBulkIDs, and none twice.
func checkBulkIDs(ids []uuid.UUID) error {
	if len(ids) == 0 {
		return invalid("Name at least one transaction.")
	}

	if len(ids) > maxBulkIDs {
		return invalid("Name at most %d transactions at once, but %d were given.", maxBulkIDs, len(ids))
	}

	seen := make(map[uuid.UUID]bool, len(ids))

	for _, id := range ids {
		if seen[id] {
			return invalid("The transaction %s is named more than once.", id)
		}

		seen[id] = true
	}

	return nil
}

// checkBulkTransactionChanges checks the changes against the rules that need no database:
// something must change, the category and the project cannot be both set and cleared, and a tag
// cannot be both added and removed.
func checkBulkTransactionChanges(changes BulkTransactionChanges) error {
	nothing := changes.CategoryID == nil && !changes.ClearCategory && changes.AccountID == nil &&
		changes.ProjectID == nil && !changes.ClearProject && len(changes.AddTagIDs) == 0 && len(changes.RemoveTagIDs) == 0
	if nothing {
		return invalid("Set at least one field to change.")
	}

	if changes.CategoryID != nil && changes.ClearCategory {
		return invalid("Set the category or clear it, not both.")
	}

	if changes.ProjectID != nil && changes.ClearProject {
		return invalid("Set the project or clear it, not both.")
	}

	adding := make(map[uuid.UUID]bool, len(changes.AddTagIDs))
	for _, id := range changes.AddTagIDs {
		adding[id] = true
	}

	for _, id := range changes.RemoveTagIDs {
		if adding[id] {
			return invalid("The tag %s is both added and removed.", id)
		}
	}

	return nil
}

// lockTransactions locks the rows of the transactions inside the database transaction, so nothing
// else changes them until it ends, and returns a not-found error naming the first ID that is not a
// transaction of the workspace. The rows are locked in ID order, so two bulk requests cannot wait
// for each other.
func lockTransactions(ctx context.Context, tx pgx.Tx, workspaceID uuid.UUID, ids []uuid.UUID) error {
	rows, err := tx.Query(ctx,
		`SELECT id FROM transactions
		WHERE workspace_id = $1 AND deleted_at IS NULL AND id = ANY($2::uuid[])
		ORDER BY id FOR UPDATE`,
		workspaceID, dbx.UUIDStrings(ids),
	)
	if err != nil {
		return fmt.Errorf("lock the transactions: %w", err)
	}

	found, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return fmt.Errorf("read the locked transactions: %w", err)
	}

	if len(found) == len(ids) {
		return nil
	}

	exist := make(map[uuid.UUID]bool, len(found))
	for _, id := range found {
		exist[id] = true
	}

	for _, id := range ids {
		if !exist[id] {
			return notFound("The transaction %s does not exist.", id)
		}
	}

	return errors.New("lock the transactions: fewer rows than IDs, yet none is missing")
}

// BulkUpdateTransactions applies the changes to many transactions in one database transaction and
// returns the changed transactions in the order of the IDs. Each transaction is checked and
// written as UpdateTransaction would check and write it with the changes laid over its current
// fields. It is all or nothing: when any ID is not a transaction of the workspace, or any
// transaction would break a rule, nothing changes, and the error names the transaction.
func (s *Service) BulkUpdateTransactions(ctx context.Context, workspaceID uuid.UUID, ids []uuid.UUID, changes BulkTransactionChanges) ([]Transaction, error) {
	err := checkBulkIDs(ids)
	if err != nil {
		return nil, err
	}

	err = checkBulkTransactionChanges(changes)
	if err != nil {
		return nil, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin the bulk transaction update: %w", err)
	}

	// Rolling back after a commit is a no-op, so this only cleans up when an error returns early.
	defer func() { _ = tx.Rollback(ctx) }()

	// Everything below uses the database transaction and never the pool, so a request holds one
	// connection however many rows it changes.
	err = checkBulkTransactionReferences(ctx, tx, workspaceID, changes)
	if err != nil {
		return nil, err
	}

	err = lockTransactions(ctx, tx, workspaceID, ids)
	if err != nil {
		return nil, err
	}

	currents, err := readTransactions(ctx, tx, workspaceID, ids)
	if err != nil {
		return nil, err
	}

	currencies, err := lockAccounts(ctx, tx, workspaceID, bulkAccountIDs(currents, changes))
	if err != nil {
		return nil, err
	}

	for _, current := range currents {
		in, err := bulkTransactionInput(current, changes)
		if err == nil {
			err = checkBulkTransactionRow(in, currencies)
		}

		if err == nil {
			err = updateTransactionRow(ctx, tx, workspaceID, current.ID, in)
		}

		if err != nil {
			return nil, nameTransaction(err, current)
		}
	}

	updated, err := readTransactions(ctx, tx, workspaceID, ids)
	if err != nil {
		return nil, err
	}

	err = tx.Commit(ctx)
	if err != nil {
		return nil, fmt.Errorf("commit the bulk transaction update: %w", err)
	}

	return updated, nil
}

// checkBulkTransactionReferences checks, once for the whole batch, that the category, project and
// tags the changes name belong to the workspace. The account is checked with the accounts of the rows.
func checkBulkTransactionReferences(ctx context.Context, q dbx.Querier, workspaceID uuid.UUID, changes BulkTransactionChanges) error {
	err := checkCategory(ctx, q, workspaceID, changes.CategoryID)
	if err != nil {
		return err
	}

	err = checkProject(ctx, q, workspaceID, changes.ProjectID)
	if err != nil {
		return err
	}

	return checkTags(ctx, q, workspaceID, append(append([]uuid.UUID{}, changes.AddTagIDs...), changes.RemoveTagIDs...))
}

// bulkAccountIDs returns the IDs of every account the rows and the changes use, each once.
func bulkAccountIDs(transactions []Transaction, changes BulkTransactionChanges) []uuid.UUID {
	var ids []uuid.UUID

	if changes.AccountID != nil {
		ids = append(ids, *changes.AccountID)
	}

	for _, transaction := range transactions {
		ids = append(ids, transaction.AccountID)

		if transaction.ToAccountID != nil {
			ids = append(ids, *transaction.ToAccountID)
		}
	}

	return dbx.UniqueIDs(ids)
}

// checkBulkTransactionRow checks one changed transaction against the rules that depend on the row:
// the shape of its accounts and category, the currency of a transfer and the size of its amount
// and tag list. The references the changes name were checked once for the whole batch, and the
// text of the row is not changed in bulk. The map holds the currency of every account in use.
func checkBulkTransactionRow(in TransactionInput, currencies map[uuid.UUID]string) error {
	err := checkAmount(in.AmountMinor)
	if err != nil {
		return err
	}

	err = checkTagCount(in.TagIDs)
	if err != nil {
		return err
	}

	err = checkTransactionShape(in)
	if err != nil {
		return err
	}

	return checkTransactionCurrencies(in, currencies)
}

// bulkTransactionInput lays the changes over a transaction's current fields, giving the full input
// an update takes. It refuses a category for a transfer, which has none.
func bulkTransactionInput(transaction Transaction, changes BulkTransactionChanges) (TransactionInput, error) {
	in := TransactionInput{
		Kind:        transaction.Kind,
		AmountMinor: transaction.AmountMinor,
		OccurredOn:  transaction.OccurredOn,
		AccountID:   transaction.AccountID,
		ToAccountID: transaction.ToAccountID,
		CategoryID:  transaction.CategoryID,
		ProjectID:   transaction.ProjectID,
		Payee:       transaction.Payee,
		Note:        transaction.Note,
		TagIDs:      changeTags(transaction.TagIDs, changes.AddTagIDs, changes.RemoveTagIDs),
	}

	if changes.CategoryID != nil {
		if transaction.Kind == Transfer {
			return in, invalid("A transfer has no category.")
		}

		in.CategoryID = changes.CategoryID
	}

	if changes.ClearCategory {
		in.CategoryID = nil
	}

	if changes.ProjectID != nil {
		in.ProjectID = changes.ProjectID
	}

	if changes.ClearProject {
		in.ProjectID = nil
	}

	if changes.AccountID != nil {
		in.AccountID = *changes.AccountID
	}

	return in, nil
}

// changeTags returns the tags a transaction has after the change: its current ones plus those to
// add, minus those to remove.
func changeTags(current, add, remove []uuid.UUID) []uuid.UUID {
	removed := make(map[uuid.UUID]bool, len(remove))
	for _, id := range remove {
		removed[id] = true
	}

	result := make([]uuid.UUID, 0, len(current)+len(add))

	for _, id := range dbx.UniqueIDs(append(append([]uuid.UUID{}, current...), add...)) {
		if !removed[id] {
			result = append(result, id)
		}
	}

	return result
}

// nameTransaction puts the transaction in front of the message of an error the user can fix, so a
// bulk request says which transaction broke a rule. It names the transaction by its payee when it
// has one, and always by its date and ID. Other errors are returned with the ID added.
func nameTransaction(err error, transaction Transaction) error {
	var userError *Error
	if !errors.As(err, &userError) {
		return fmt.Errorf("change the transaction %s: %w", transaction.ID, err)
	}

	label := fmt.Sprintf("%s on %s", transaction.ID, transaction.OccurredOn.Format("2006-01-02"))
	if transaction.Payee != "" {
		label = fmt.Sprintf("%q, %s", transaction.Payee, label)
	}

	return &Error{Kind: userError.Kind, Message: fmt.Sprintf("The transaction %s: %s", label, userError.Message)}
}

// BulkDeleteTransactions removes many transactions, each with its tag links and receipt, as
// DeleteTransaction does for one. It is all or nothing: when any ID is not a transaction of the
// workspace, nothing is removed. The receipt files are removed only after the database
// transaction commits.
func (s *Service) BulkDeleteTransactions(ctx context.Context, workspaceID uuid.UUID, ids []uuid.UUID) error {
	err := checkBulkIDs(ids)
	if err != nil {
		return err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin the bulk transaction delete: %w", err)
	}

	// Rolling back after a commit is a no-op, so this only cleans up when an error returns early.
	defer func() { _ = tx.Rollback(ctx) }()

	err = lockTransactions(ctx, tx, workspaceID, ids)
	if err != nil {
		return err
	}

	receiptKeys, err := deleteTransactions(ctx, tx, workspaceID, ids)
	if err != nil {
		return err
	}

	err = tx.Commit(ctx)
	if err != nil {
		return fmt.Errorf("commit the bulk transaction delete: %w", err)
	}

	s.removeReceiptFiles(ctx, receiptKeys)

	return nil
}
