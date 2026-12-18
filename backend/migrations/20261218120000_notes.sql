-- +goose Up

-- A note is a journal entry at a point in time. It stands alone: it is not linked to a task or any
-- other row. noted_at is when the note is about, which the user can set apart from created_at.
CREATE TABLE notes (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    workspace_id UUID NOT NULL REFERENCES workspaces(id),
    author_id UUID NOT NULL REFERENCES users(id),
    body TEXT NOT NULL,
    noted_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT notes_body_length CHECK (char_length(body) BETWEEN 1 AND 20000)
);

CREATE INDEX notes_workspace_noted_at_idx ON notes (workspace_id, noted_at DESC)
WHERE deleted_at IS NULL;

CREATE TRIGGER notes_set_updated_at BEFORE UPDATE ON notes
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- +goose Down

DROP TABLE notes;
