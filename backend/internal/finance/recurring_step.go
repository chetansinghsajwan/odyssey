package finance

import (
	"context"
	"fmt"
	"time"

	"github.com/chetansinghsajwan/odyssey/backend/internal/dbx"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// ConfirmInput changes one occurrence when a rule is confirmed. A nil field keeps the rule's
// value.
type ConfirmInput struct {
	// OccurredOn is the date of the transaction. It defaults to the rule's due date.
	OccurredOn *time.Time

	// AmountMinor is the amount of the transaction. It defaults to the rule's amount.
	AmountMinor *int64

	// ExpectedDueOn is the due date the client saw. When the rule is due on another date, because
	// it was already confirmed or skipped, the confirm fails with a conflict and changes nothing.
	// Nil skips the check.
	ExpectedDueOn *time.Time
}

// ruleStep is what moving a rule on needs: where it is and how it repeats.
type ruleStep struct {
	// frequency is how the rule repeats.
	frequency Frequency

	// anchorOn is the date the rule started on.
	anchorOn time.Time

	// nextDueOn is the occurrence being confirmed or skipped.
	nextDueOn time.Time

	// accountIDs are the account of the rule and, for a transfer, its target.
	accountIDs []uuid.UUID
}

// lockRule reads a rule's schedule and locks the row until the transaction ends, so two
// confirmations of the same occurrence cannot both go through.
func lockRule(ctx context.Context, tx pgx.Tx, workspaceID, ruleID uuid.UUID) (ruleStep, error) {
	var (
		step        ruleStep
		accountID   uuid.UUID
		toAccountID *uuid.UUID
	)

	err := tx.QueryRow(ctx,
		`SELECT frequency::text, anchor_on, next_due_on, account_id, to_account_id FROM recurring_rules
		WHERE id = $1 AND workspace_id = $2 AND deleted_at IS NULL
		FOR UPDATE`,
		ruleID, workspaceID,
	).Scan(&step.frequency, &step.anchorOn, &step.nextDueOn, &accountID, &toAccountID)
	if dbx.IsNoRows(err) {
		return ruleStep{}, notFound("The recurring rule does not exist.")
	}

	if err != nil {
		return ruleStep{}, fmt.Errorf("lock the recurring rule: %w", err)
	}

	step.accountIDs = []uuid.UUID{accountID}
	if toAccountID != nil {
		step.accountIDs = append(step.accountIDs, *toAccountID)
	}

	return step, nil
}

// checkDueOn returns a conflict error when the client expected the rule to be due on another date
// than it is, which means the occurrence it saw was already confirmed or skipped. A nil date
// skips the check.
func checkDueOn(step ruleStep, expected *time.Time) error {
	if expected != nil && !dateOnly(*expected).Equal(step.nextDueOn) {
		return conflict("The rule is no longer due on %s. Reload it and try again.", dateOnly(*expected).Format("2006-01-02"))
	}

	return nil
}

// advanceRule moves a rule to the occurrence after the one it was on.
func advanceRule(ctx context.Context, tx pgx.Tx, ruleID uuid.UUID, step ruleStep) error {
	_, err := tx.Exec(ctx,
		`UPDATE recurring_rules SET next_due_on = $2 WHERE id = $1`,
		ruleID, nextDue(step.frequency, step.anchorOn, step.nextDueOn),
	)
	if err != nil {
		return fmt.Errorf("move the recurring rule on: %w", err)
	}

	return nil
}

// ConfirmRecurringRule turns the next due occurrence of a rule into a transaction and moves the
// rule to its following date, in one database transaction. The date and the amount of this one
// occurrence can be changed; the rule's own values and its due schedule are not.
func (s *Service) ConfirmRecurringRule(ctx context.Context, workspaceID, ruleID uuid.UUID, in ConfirmInput) (Transaction, error) {
	if in.AmountMinor != nil {
		err := checkAmount(*in.AmountMinor)
		if err != nil {
			return Transaction{}, err
		}
	}

	var occurredOn *time.Time

	if in.OccurredOn != nil {
		date := dateOnly(*in.OccurredOn)
		occurredOn = &date
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Transaction{}, fmt.Errorf("begin the rule confirm: %w", err)
	}

	// Rolling back after a commit is a no-op, so this only cleans up when an error returns early.
	defer func() { _ = tx.Rollback(ctx) }()

	step, err := lockRule(ctx, tx, workspaceID, ruleID)
	if err != nil {
		return Transaction{}, err
	}

	err = checkDueOn(step, in.ExpectedDueOn)
	if err != nil {
		return Transaction{}, err
	}

	// The accounts stay locked until the commit, so none is deleted while the transaction is
	// written for it.
	_, err = lockAccounts(ctx, tx, workspaceID, step.accountIDs)
	if err != nil {
		return Transaction{}, err
	}

	var transactionID uuid.UUID

	err = tx.QueryRow(ctx,
		`INSERT INTO transactions (workspace_id, kind, amount_minor, occurred_on, account_id,
			to_account_id, category_id, payee, note, recurring_rule_id)
		SELECT workspace_id, kind, COALESCE($3::bigint, amount_minor), COALESCE($4::date, next_due_on),
			account_id, to_account_id, category_id, payee, note, id
		FROM recurring_rules
		WHERE id = $1 AND workspace_id = $2
		RETURNING id`,
		ruleID, workspaceID, in.AmountMinor, occurredOn,
	).Scan(&transactionID)
	if err != nil {
		return Transaction{}, fmt.Errorf("insert the transaction of the rule: %w", err)
	}

	_, err = tx.Exec(ctx,
		`INSERT INTO transaction_tags (transaction_id, tag_id)
		SELECT $1, tag_id FROM recurring_rule_tags
		WHERE recurring_rule_id = $2 AND deleted_at IS NULL`,
		transactionID, ruleID,
	)
	if err != nil {
		return Transaction{}, fmt.Errorf("copy the tags of the rule: %w", err)
	}

	err = advanceRule(ctx, tx, ruleID, step)
	if err != nil {
		return Transaction{}, err
	}

	err = tx.Commit(ctx)
	if err != nil {
		return Transaction{}, fmt.Errorf("commit the rule confirm: %w", err)
	}

	return s.GetTransaction(ctx, workspaceID, transactionID)
}

// SkipRecurringRule moves a rule past its next due occurrence without making a transaction. When
// expectedDueOn is set and the rule is due on another date, it returns a conflict error and
// changes nothing.
func (s *Service) SkipRecurringRule(ctx context.Context, workspaceID, ruleID uuid.UUID, expectedDueOn *time.Time) (RecurringRule, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return RecurringRule{}, fmt.Errorf("begin the rule skip: %w", err)
	}

	// Rolling back after a commit is a no-op, so this only cleans up when an error returns early.
	defer func() { _ = tx.Rollback(ctx) }()

	step, err := lockRule(ctx, tx, workspaceID, ruleID)
	if err != nil {
		return RecurringRule{}, err
	}

	err = checkDueOn(step, expectedDueOn)
	if err != nil {
		return RecurringRule{}, err
	}

	err = advanceRule(ctx, tx, ruleID, step)
	if err != nil {
		return RecurringRule{}, err
	}

	err = tx.Commit(ctx)
	if err != nil {
		return RecurringRule{}, fmt.Errorf("commit the rule skip: %w", err)
	}

	return s.getRule(ctx, workspaceID, ruleID)
}
