package finance

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// CreateTransaction adds a transaction to the workspace. With a repeat it also makes a recurring
// rule whose first due date follows the transaction's date, and links the two.
func (s *Service) CreateTransaction(ctx context.Context, workspaceID uuid.UUID, in TransactionInput) (Transaction, error) {
	in, err := s.checkTransactionInput(ctx, workspaceID, in)
	if err != nil {
		return Transaction{}, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Transaction{}, fmt.Errorf("begin the transaction insert: %w", err)
	}

	// Rolling back after a commit is a no-op, so this only cleans up when an error returns early.
	defer func() { _ = tx.Rollback(ctx) }()

	var ruleID *uuid.UUID

	if in.Repeat != "" {
		id, err := insertRule(ctx, tx, workspaceID, in)
		if err != nil {
			return Transaction{}, err
		}

		ruleID = &id
	}

	var transactionID uuid.UUID

	err = tx.QueryRow(ctx,
		`INSERT INTO transactions (workspace_id, kind, amount_minor, occurred_on, account_id,
			to_account_id, category_id, payee, note, recurring_rule_id)
		VALUES ($1, $2::transaction_kind, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id`,
		workspaceID, in.Kind, in.AmountMinor, in.OccurredOn, in.AccountID, in.ToAccountID,
		in.CategoryID, in.Payee, in.Note, ruleID,
	).Scan(&transactionID)
	if err != nil {
		return Transaction{}, fmt.Errorf("insert the transaction: %w", err)
	}

	err = setTags(ctx, tx, transactionTags, transactionID, in.TagIDs)
	if err != nil {
		return Transaction{}, err
	}

	err = tx.Commit(ctx)
	if err != nil {
		return Transaction{}, fmt.Errorf("commit the transaction insert: %w", err)
	}

	return s.GetTransaction(ctx, workspaceID, transactionID)
}

// UpdateTransaction replaces all of a transaction's fields. The repeat is ignored: a recurring
// rule is changed through its own operations, and the transaction keeps its link to the rule and
// its receipt.
func (s *Service) UpdateTransaction(ctx context.Context, workspaceID, transactionID uuid.UUID, in TransactionInput) (Transaction, error) {
	in.Repeat = ""

	in, err := s.checkTransactionInput(ctx, workspaceID, in)
	if err != nil {
		return Transaction{}, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Transaction{}, fmt.Errorf("begin the transaction update: %w", err)
	}

	// Rolling back after a commit is a no-op, so this only cleans up when an error returns early.
	defer func() { _ = tx.Rollback(ctx) }()

	err = tx.QueryRow(ctx,
		`UPDATE transactions SET kind = $3::transaction_kind, amount_minor = $4, occurred_on = $5,
			account_id = $6, to_account_id = $7, category_id = $8, payee = $9, note = $10
		WHERE id = $1 AND workspace_id = $2 AND deleted_at IS NULL
		RETURNING id`,
		transactionID, workspaceID, in.Kind, in.AmountMinor, in.OccurredOn, in.AccountID,
		in.ToAccountID, in.CategoryID, in.Payee, in.Note,
	).Scan(&transactionID)
	if isNoRows(err) {
		return Transaction{}, notFound("The transaction does not exist.")
	}

	if err != nil {
		return Transaction{}, fmt.Errorf("update the transaction: %w", err)
	}

	err = setTags(ctx, tx, transactionTags, transactionID, in.TagIDs)
	if err != nil {
		return Transaction{}, err
	}

	err = tx.Commit(ctx)
	if err != nil {
		return Transaction{}, fmt.Errorf("commit the transaction update: %w", err)
	}

	return s.GetTransaction(ctx, workspaceID, transactionID)
}

// DeleteTransaction removes a transaction, its tag links and its receipt, file included.
func (s *Service) DeleteTransaction(ctx context.Context, workspaceID, transactionID uuid.UUID) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin the transaction delete: %w", err)
	}

	// Rolling back after a commit is a no-op, so this only cleans up when an error returns early.
	defer func() { _ = tx.Rollback(ctx) }()

	result, err := tx.Exec(ctx,
		`UPDATE transactions SET deleted_at = now()
		WHERE id = $1 AND workspace_id = $2 AND deleted_at IS NULL`,
		transactionID, workspaceID,
	)
	if err != nil {
		return fmt.Errorf("delete the transaction: %w", err)
	}

	if result.RowsAffected() == 0 {
		return notFound("The transaction does not exist.")
	}

	_, err = tx.Exec(ctx,
		`UPDATE transaction_tags SET deleted_at = now() WHERE transaction_id = $1 AND deleted_at IS NULL`,
		transactionID,
	)
	if err != nil {
		return fmt.Errorf("delete the tag links of the transaction: %w", err)
	}

	rows, err := tx.Query(ctx,
		`UPDATE receipts SET deleted_at = now()
		WHERE transaction_id = $1 AND deleted_at IS NULL RETURNING id`,
		transactionID,
	)
	if err != nil {
		return fmt.Errorf("delete the receipt of the transaction: %w", err)
	}

	receiptKeys, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return fmt.Errorf("read the deleted receipt: %w", err)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return fmt.Errorf("commit the transaction delete: %w", err)
	}

	s.removeReceiptFiles(ctx, receiptKeys)

	return nil
}
