-- +goose Up

-- The list of a workspace's dependencies filters on the workspace. The unique
-- index and the successor index already cover the loop check.
CREATE INDEX task_dependencies_workspace_id_idx ON task_dependencies (
    workspace_id
) WHERE deleted_at IS NULL;

-- +goose Down

DROP INDEX task_dependencies_workspace_id_idx;
