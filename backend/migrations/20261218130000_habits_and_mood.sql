-- +goose Up

-- A habit is something a user wants to do every day. It is private to its owner. A habit is
-- ticked per day in habit_checks, and unticking removes the row. Habit names are unique per
-- owner without regard to case.
CREATE TABLE habits (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    workspace_id UUID NOT NULL REFERENCES workspaces(id),
    owner_id UUID NOT NULL REFERENCES users(id),
    name TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT habits_name_length CHECK (char_length(name) BETWEEN 1 AND 100)
);

CREATE UNIQUE INDEX habits_name_key ON habits (workspace_id, owner_id, lower(name))
WHERE deleted_at IS NULL;

CREATE TRIGGER habits_set_updated_at BEFORE UPDATE ON habits
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- A tick: the habit was done on this calendar day.
CREATE TABLE habit_checks (
    habit_id UUID NOT NULL REFERENCES habits(id),
    day DATE NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (habit_id, day)
);

-- A mood entry is how a user felt at a point in time, from 1 (worst) to 5 (best), with an
-- optional note. It is private to its author.
CREATE TABLE mood_entries (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    workspace_id UUID NOT NULL REFERENCES workspaces(id),
    user_id UUID NOT NULL REFERENCES users(id),
    level SMALLINT NOT NULL,
    note TEXT NOT NULL DEFAULT '',
    logged_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT mood_entries_level_range CHECK (level BETWEEN 1 AND 5),
    CONSTRAINT mood_entries_note_length CHECK (char_length(note) <= 1000)
);

CREATE INDEX mood_entries_user_logged_at_idx ON mood_entries (workspace_id, user_id, logged_at DESC)
WHERE deleted_at IS NULL;

CREATE TRIGGER mood_entries_set_updated_at BEFORE UPDATE ON mood_entries
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- +goose Down

DROP TABLE mood_entries;
DROP TABLE habit_checks;
DROP TABLE habits;
