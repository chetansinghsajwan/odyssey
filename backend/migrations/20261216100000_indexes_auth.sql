-- +goose Up

-- Finds the workspaces of a user. The unique index on workspace_members starts with the
-- workspace, so it cannot serve a lookup by user.
CREATE INDEX workspace_members_user_id_idx ON workspace_members (user_id)
WHERE deleted_at IS NULL;

-- +goose Down

DROP INDEX workspace_members_user_id_idx;
