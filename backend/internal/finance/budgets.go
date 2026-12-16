package finance

import (
	"context"
	"fmt"

	"github.com/chetansinghsajwan/odyssey/backend/internal/dbx"

	"github.com/google/uuid"
)

// Budget is the most to spend in a category each calendar month.
type Budget struct {
	// CategoryID is the category the budget limits. A category has at most one budget.
	CategoryID uuid.UUID

	// AmountMinor is the monthly limit in minor units.
	AmountMinor int64

	// CurrencyCode is the currency of the limit.
	CurrencyCode string
}

// BudgetInput is what a client sends to set a budget.
type BudgetInput struct {
	// AmountMinor is the monthly limit in minor units. It must be above zero.
	AmountMinor int64

	// CurrencyCode is the ISO 4217 code of the limit. Empty means the workspace's currency.
	CurrencyCode string
}

// ListBudgets returns the workspace's budgets in the order they were set.
func (s *Service) ListBudgets(ctx context.Context, workspaceID uuid.UUID) ([]Budget, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT category_id, amount_minor, currency_code
		FROM budgets
		WHERE workspace_id = $1 AND deleted_at IS NULL
		ORDER BY created_at, id`,
		workspaceID,
	)
	if err != nil {
		return nil, fmt.Errorf("list the budgets: %w", err)
	}
	defer rows.Close()

	budgets := []Budget{}

	for rows.Next() {
		var budget Budget

		err = rows.Scan(&budget.CategoryID, &budget.AmountMinor, &budget.CurrencyCode)
		if err != nil {
			return nil, fmt.Errorf("read a budget: %w", err)
		}

		budgets = append(budgets, budget)
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("list the budgets: %w", err)
	}

	return budgets, nil
}

// PutBudget sets the monthly budget of a category: it adds the budget, or replaces the amount and
// the currency of the one the category has.
func (s *Service) PutBudget(ctx context.Context, workspaceID, categoryID uuid.UUID, in BudgetInput) (Budget, error) {
	err := checkAmount(in.AmountMinor)
	if err != nil {
		return Budget{}, err
	}

	currencyCode, err := resolveCurrencyCode(ctx, s.pool, workspaceID, in.CurrencyCode)
	if err != nil {
		return Budget{}, err
	}

	found, err := dbx.Exists(ctx, s.pool,
		`SELECT EXISTS (
			SELECT 1 FROM categories WHERE id = $1 AND workspace_id = $2 AND deleted_at IS NULL
		)`,
		categoryID, workspaceID,
	)
	if err != nil {
		return Budget{}, err
	}

	if !found {
		return Budget{}, notFound("The category does not exist.")
	}

	var budget Budget

	err = s.pool.QueryRow(ctx,
		`INSERT INTO budgets (workspace_id, category_id, amount_minor, currency_code)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (category_id) WHERE deleted_at IS NULL DO UPDATE
		SET amount_minor = EXCLUDED.amount_minor, currency_code = EXCLUDED.currency_code
		RETURNING category_id, amount_minor, currency_code`,
		workspaceID, categoryID, in.AmountMinor, currencyCode,
	).Scan(&budget.CategoryID, &budget.AmountMinor, &budget.CurrencyCode)
	if err != nil {
		return Budget{}, fmt.Errorf("put the budget: %w", err)
	}

	return budget, nil
}

// DeleteBudget removes the monthly budget of a category.
func (s *Service) DeleteBudget(ctx context.Context, workspaceID, categoryID uuid.UUID) error {
	result, err := s.pool.Exec(ctx,
		`UPDATE budgets SET deleted_at = now()
		WHERE category_id = $1 AND workspace_id = $2 AND deleted_at IS NULL`,
		categoryID, workspaceID,
	)
	if err != nil {
		return fmt.Errorf("delete the budget: %w", err)
	}

	if result.RowsAffected() == 0 {
		return notFound("The category has no budget.")
	}

	return nil
}
