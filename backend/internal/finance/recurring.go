package finance

import (
	"context"
	"fmt"
	"time"

	"github.com/chetansinghsajwan/odyssey/backend/internal/dbx"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// RecurringRule repeats a transaction. Nothing runs by itself: the rule says when the next
// occurrence is due, and the user confirms it into a transaction or skips it.
type RecurringRule struct {
	// ID is the rule's primary key.
	ID uuid.UUID

	// Kind is expense, income or transfer.
	Kind TransactionKind

	// AmountMinor is the amount of each occurrence in minor units.
	AmountMinor int64

	// CurrencyCode is the currency of the account.
	CurrencyCode string

	// AccountID is the account the money leaves or enters.
	AccountID uuid.UUID

	// ToAccountID is the account a transfer pays into, or nil.
	ToAccountID *uuid.UUID

	// CategoryID is the category of each occurrence, or nil.
	CategoryID *uuid.UUID

	// Payee is who is paid or who pays.
	Payee string

	// Note is free text.
	Note string

	// TagIDs are the tags each occurrence carries.
	TagIDs []uuid.UUID

	// Frequency is weekly, monthly or yearly.
	Frequency Frequency

	// NextDueOn is the date of the next occurrence.
	NextDueOn time.Time
}

// ruleQuery selects the recurring rules of a workspace with the IDs of their tags. It takes the
// workspace and an optional rule ID, which narrows the result to that rule.
const ruleQuery = `
SELECT r.id, r.kind::text, r.amount_minor, a.currency_code, r.account_id, r.to_account_id,
	r.category_id, r.payee, r.note, r.frequency::text, r.next_due_on,
	COALESCE(array_agg(rt.tag_id::text) FILTER (WHERE rt.tag_id IS NOT NULL), '{}')
FROM recurring_rules AS r
INNER JOIN accounts AS a ON a.id = r.account_id
LEFT JOIN recurring_rule_tags AS rt ON rt.recurring_rule_id = r.id AND rt.deleted_at IS NULL
WHERE r.workspace_id = $1 AND r.deleted_at IS NULL AND ($2::uuid IS NULL OR r.id = $2)
GROUP BY r.id, a.currency_code
ORDER BY r.next_due_on, r.created_at, r.id`

// scanRule reads one row of ruleQuery.
func scanRule(row pgx.Row) (RecurringRule, error) {
	var (
		rule    RecurringRule
		tagText []string
	)

	err := row.Scan(
		&rule.ID, &rule.Kind, &rule.AmountMinor, &rule.CurrencyCode, &rule.AccountID,
		&rule.ToAccountID, &rule.CategoryID, &rule.Payee, &rule.Note, &rule.Frequency,
		&rule.NextDueOn, &tagText,
	)
	if err != nil {
		return RecurringRule{}, err
	}

	rule.TagIDs, err = parseUUIDs(tagText)
	if err != nil {
		return RecurringRule{}, fmt.Errorf("read the tags of rule %s: %w", rule.ID, err)
	}

	return rule, nil
}

// ListRecurringRules returns the workspace's recurring rules, the next due first.
func (s *Service) ListRecurringRules(ctx context.Context, workspaceID uuid.UUID) ([]RecurringRule, error) {
	rows, err := s.pool.Query(ctx, ruleQuery, workspaceID, nil)
	if err != nil {
		return nil, fmt.Errorf("list the recurring rules: %w", err)
	}
	defer rows.Close()

	rules := []RecurringRule{}

	for rows.Next() {
		rule, err := scanRule(rows)
		if err != nil {
			return nil, fmt.Errorf("read a recurring rule: %w", err)
		}

		rules = append(rules, rule)
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("list the recurring rules: %w", err)
	}

	return rules, nil
}

// getRule returns one recurring rule of the workspace.
func (s *Service) getRule(ctx context.Context, workspaceID, ruleID uuid.UUID) (RecurringRule, error) {
	rule, err := scanRule(s.pool.QueryRow(ctx, ruleQuery, workspaceID, ruleID))
	if dbx.IsNoRows(err) {
		return RecurringRule{}, notFound("The recurring rule does not exist.")
	}

	if err != nil {
		return RecurringRule{}, fmt.Errorf("get the recurring rule: %w", err)
	}

	return rule, nil
}

// insertRule makes the recurring rule of a transaction that repeats. The transaction's date is
// the rule's anchor, and the first occurrence is the one after it.
func insertRule(ctx context.Context, tx pgx.Tx, workspaceID uuid.UUID, in TransactionInput) (uuid.UUID, error) {
	var ruleID uuid.UUID

	err := tx.QueryRow(ctx,
		`INSERT INTO recurring_rules (workspace_id, kind, amount_minor, account_id, to_account_id,
			category_id, payee, note, frequency, anchor_on, next_due_on)
		VALUES ($1, $2::transaction_kind, $3, $4, $5, $6, $7, $8, $9::recurring_frequency, $10, $11)
		RETURNING id`,
		workspaceID, in.Kind, in.AmountMinor, in.AccountID, in.ToAccountID, in.CategoryID,
		in.Payee, in.Note, in.Repeat, in.OccurredOn, nextDue(in.Repeat, in.OccurredOn, in.OccurredOn),
	).Scan(&ruleID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("insert the recurring rule: %w", err)
	}

	err = setTags(ctx, tx, ruleTags, ruleID, in.TagIDs)
	if err != nil {
		return uuid.Nil, err
	}

	return ruleID, nil
}

// DeleteRecurringRule stops a recurring rule. The transactions already made from it stay.
func (s *Service) DeleteRecurringRule(ctx context.Context, workspaceID, ruleID uuid.UUID) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin the rule delete: %w", err)
	}

	// Rolling back after a commit is a no-op, so this only cleans up when an error returns early.
	defer func() { _ = tx.Rollback(ctx) }()

	result, err := tx.Exec(ctx,
		`UPDATE recurring_rules SET deleted_at = now()
		WHERE id = $1 AND workspace_id = $2 AND deleted_at IS NULL`,
		ruleID, workspaceID,
	)
	if err != nil {
		return fmt.Errorf("delete the recurring rule: %w", err)
	}

	if result.RowsAffected() == 0 {
		return notFound("The recurring rule does not exist.")
	}

	_, err = tx.Exec(ctx,
		`UPDATE recurring_rule_tags SET deleted_at = now() WHERE recurring_rule_id = $1 AND deleted_at IS NULL`,
		ruleID,
	)
	if err != nil {
		return fmt.Errorf("delete the tag links of the rule: %w", err)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return fmt.Errorf("commit the rule delete: %w", err)
	}

	return nil
}
