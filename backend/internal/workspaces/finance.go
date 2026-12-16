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

// presetAccountName is the name of the one account a new workspace starts with: cash in the
// currency of the workspace.
const presetAccountName = "Cash"

// createFinancePresets gives a workspace its preset categories and its Cash account, which is in
// the given currency.
func createFinancePresets(ctx context.Context, tx pgx.Tx, workspaceID uuid.UUID, currencyCode string) error {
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
		workspaceID, presetAccountName, currencyCode,
	)
	if err != nil {
		return fmt.Errorf("insert the preset account: %w", err)
	}

	return nil
}
