package finance

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// transactionQuery selects the transactions of a workspace with the IDs of their tags and their
// receipt. Its arguments are the workspace, an optional transaction ID, the date range, the
// account, category and tag, the kind and the search text; a NULL argument does not filter.
const transactionQuery = `
SELECT t.id, t.kind::text, t.amount_minor, a.currency_code, t.occurred_on, t.account_id,
	t.to_account_id, t.category_id, t.payee, t.note, r.id, t.created_at, t.updated_at,
	rc.file_name, rc.content_type, rc.size_bytes,
	COALESCE(array_agg(tt.tag_id::text) FILTER (WHERE tt.tag_id IS NOT NULL), '{}')
FROM transactions AS t
INNER JOIN accounts AS a ON a.id = t.account_id
LEFT JOIN recurring_rules AS r ON r.id = t.recurring_rule_id AND r.deleted_at IS NULL
LEFT JOIN receipts AS rc ON rc.transaction_id = t.id AND rc.deleted_at IS NULL
LEFT JOIN transaction_tags AS tt ON tt.transaction_id = t.id AND tt.deleted_at IS NULL
WHERE t.workspace_id = $1 AND t.deleted_at IS NULL
	AND ($2::uuid IS NULL OR t.id = $2)
	AND ($3::date IS NULL OR t.occurred_on >= $3)
	AND ($4::date IS NULL OR t.occurred_on <= $4)
	AND ($5::uuid IS NULL OR t.account_id = $5 OR t.to_account_id = $5)
	AND ($6::uuid IS NULL OR t.category_id = $6)
	AND ($7::uuid IS NULL OR EXISTS (
		SELECT 1 FROM transaction_tags AS f
		WHERE f.transaction_id = t.id AND f.tag_id = $7 AND f.deleted_at IS NULL
	))
	AND ($8::text IS NULL OR t.kind::text = $8)
	AND ($9::text IS NULL
		OR strpos(lower(t.payee), lower($9)) > 0 OR strpos(lower(t.note), lower($9)) > 0)
GROUP BY t.id, a.currency_code, r.id, rc.id
ORDER BY t.occurred_on DESC, t.created_at DESC, t.id DESC`

// scanTransaction reads one row of transactionQuery.
func scanTransaction(row pgx.Row) (Transaction, error) {
	var (
		transaction Transaction
		tagText     []string
		fileName    *string
		contentType *string
		sizeBytes   *int64
	)

	err := row.Scan(
		&transaction.ID, &transaction.Kind, &transaction.AmountMinor, &transaction.CurrencyCode,
		&transaction.OccurredOn, &transaction.AccountID, &transaction.ToAccountID,
		&transaction.CategoryID, &transaction.Payee, &transaction.Note,
		&transaction.RecurringRuleID, &transaction.CreatedAt, &transaction.UpdatedAt,
		&fileName, &contentType, &sizeBytes, &tagText,
	)
	if err != nil {
		return Transaction{}, err
	}

	transaction.TagIDs, err = parseUUIDs(tagText)
	if err != nil {
		return Transaction{}, fmt.Errorf("read the tags of transaction %s: %w", transaction.ID, err)
	}

	if fileName != nil && contentType != nil && sizeBytes != nil {
		transaction.Receipt = &Receipt{FileName: *fileName, ContentType: *contentType, SizeBytes: *sizeBytes}
	}

	return transaction, nil
}

// ListTransactions returns the workspace's transactions that match the filter, newest date first
// and, within a date, the last created first.
func (s *Service) ListTransactions(ctx context.Context, workspaceID uuid.UUID, filter TransactionFilter) ([]Transaction, error) {
	var kind *string

	if filter.Kind != "" {
		if !filter.Kind.valid() {
			return nil, invalid("The kind must be expense, income or transfer.")
		}

		text := string(filter.Kind)
		kind = &text
	}

	var search *string

	if text := strings.TrimSpace(filter.Search); text != "" {
		search = &text
	}

	rows, err := s.pool.Query(ctx, transactionQuery,
		workspaceID, nil, filter.From, filter.To, filter.AccountID, filter.CategoryID, filter.TagID, kind, search,
	)
	if err != nil {
		return nil, fmt.Errorf("list the transactions: %w", err)
	}
	defer rows.Close()

	transactions := []Transaction{}

	for rows.Next() {
		transaction, err := scanTransaction(rows)
		if err != nil {
			return nil, fmt.Errorf("read a transaction: %w", err)
		}

		transactions = append(transactions, transaction)
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("list the transactions: %w", err)
	}

	return transactions, nil
}

// GetTransaction returns one transaction of the workspace.
func (s *Service) GetTransaction(ctx context.Context, workspaceID, transactionID uuid.UUID) (Transaction, error) {
	transaction, err := scanTransaction(s.pool.QueryRow(ctx, transactionQuery,
		workspaceID, transactionID, nil, nil, nil, nil, nil, nil, nil,
	))
	if isNoRows(err) {
		return Transaction{}, notFound("The transaction does not exist.")
	}

	if err != nil {
		return Transaction{}, fmt.Errorf("get the transaction: %w", err)
	}

	return transaction, nil
}
