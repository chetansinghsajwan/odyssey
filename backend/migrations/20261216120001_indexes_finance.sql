-- +goose Up

-- ListBudgets reads the budgets of a workspace. The only other index on budgets is by category.
CREATE INDEX budgets_workspace_id_idx ON budgets (workspace_id)
WHERE deleted_at IS NULL;

-- +goose Down

DROP INDEX budgets_workspace_id_idx;
