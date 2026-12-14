-- +goose Up

-- A note a workspace member leaves on a task. Only its author changes or removes it. The comments
-- of a task go with it: the task is soft-deleted, so the code soft-deletes them in step, and the
-- cascade covers a task row that is ever removed for real.
CREATE TABLE task_comments (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    workspace_id UUID NOT NULL REFERENCES workspaces(id),
    task_id UUID NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    author_id UUID NOT NULL REFERENCES users(id),
    body TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT task_comments_body_length CHECK (char_length(body) BETWEEN 1 AND 4000)
);

CREATE INDEX task_comments_task_id_idx ON task_comments (task_id, created_at);
CREATE INDEX task_comments_workspace_id_idx ON task_comments (workspace_id);
CREATE INDEX task_comments_author_id_idx ON task_comments (author_id);

CREATE TRIGGER task_comments_set_updated_at BEFORE UPDATE ON task_comments
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- +goose Down

DROP TABLE task_comments;
