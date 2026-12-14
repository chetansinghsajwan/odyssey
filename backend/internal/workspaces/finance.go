package workspaces

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// presetCategories are the categories a new workspace starts with. The color index picks one of
// the six chart colors. Keep this list in step with the migration that seeds existing workspaces.
var presetCategories = []struct {
	name       string
	colorIndex int
}{
	{"Housing", 1},
	{"Food and drink", 2},
	{"Groceries", 3},
	{"Transport", 4},
	{"Entertainment", 5},
	{"Bills", 6},
	{"Income", 3},
}

// presetAccountName and presetAccountCurrency describe the one account a new workspace starts
// with: cash in rupees.
const (
	presetAccountName     = "Cash"
	presetAccountCurrency = "INR"
)

// createFinancePresets gives a workspace its preset categories and its Cash account.
func createFinancePresets(ctx context.Context, tx pgx.Tx, workspaceID uuid.UUID) error {
	for _, category := range presetCategories {
		_, err := tx.Exec(ctx,
			`INSERT INTO categories (workspace_id, name, color_index) VALUES ($1, $2, $3)`,
			workspaceID, category.name, category.colorIndex,
		)
		if err != nil {
			return fmt.Errorf("insert the preset category %q: %w", category.name, err)
		}
	}

	_, err := tx.Exec(ctx,
		`INSERT INTO accounts (workspace_id, name, kind, currency_code)
		VALUES ($1, $2, 'cash', $3)`,
		workspaceID, presetAccountName, presetAccountCurrency,
	)
	if err != nil {
		return fmt.Errorf("insert the preset account: %w", err)
	}

	return nil
}
