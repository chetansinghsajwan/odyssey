-- +goose Up

-- Keeps updated_at current whenever a row changes. Every table below has a trigger that calls it.
-- +goose StatementBegin
CREATE FUNCTION set_updated_at() RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- A status groups into one of three categories, so reports and sync can tell what means done.
CREATE TYPE status_category AS ENUM ('to_do', 'in_progress', 'done');

CREATE TYPE task_priority AS ENUM ('none', 'low', 'medium', 'high', 'urgent');

CREATE TYPE dependency_type AS ENUM (
    'finish_to_start',
    'start_to_start',
    'finish_to_finish',
    'start_to_finish'
);

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    email TEXT NOT NULL,
    display_name TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX users_email_key ON users (lower(email)) WHERE deleted_at IS NULL;

-- Every record belongs to a workspace. A personal workspace has one member; a team workspace has many.
CREATE TABLE workspaces (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    name TEXT NOT NULL,
    is_personal BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE TABLE workspace_members (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    workspace_id UUID NOT NULL REFERENCES workspaces(id),
    user_id UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX workspace_members_key ON workspace_members (workspace_id, user_id)
WHERE deleted_at IS NULL;

CREATE TABLE statuses (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    workspace_id UUID NOT NULL REFERENCES workspaces(id),
    name TEXT NOT NULL,
    category STATUS_CATEGORY NOT NULL,
    position INTEGER NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX statuses_name_key ON statuses (
    workspace_id, lower(name)
) WHERE deleted_at IS NULL;

-- Start and end are timestamps and the duration is in hours of working time. When the end is pinned,
-- changing the start changes the duration; otherwise it changes the end.
CREATE TABLE tasks (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    workspace_id UUID NOT NULL REFERENCES workspaces(id),
    parent_id UUID REFERENCES tasks(id),
    title TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    assignee_id UUID REFERENCES users(id),
    status_id UUID NOT NULL REFERENCES statuses(id),
    priority TASK_PRIORITY NOT NULL DEFAULT 'none',
    starts_at TIMESTAMPTZ,
    ends_at TIMESTAMPTZ,
    duration_hours NUMERIC(8, 2),
    is_end_pinned BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT tasks_not_own_parent CHECK (parent_id <> id),
    CONSTRAINT tasks_end_after_start CHECK (
        starts_at IS NULL OR ends_at IS NULL OR ends_at >= starts_at
    ),
    CONSTRAINT tasks_duration_not_negative CHECK (duration_hours IS NULL OR duration_hours >= 0)
);

CREATE INDEX tasks_workspace_id_idx ON tasks (workspace_id);
CREATE INDEX tasks_parent_id_idx ON tasks (parent_id);
CREATE INDEX tasks_assignee_id_idx ON tasks (assignee_id);
CREATE INDEX tasks_status_id_idx ON tasks (status_id);

-- The lag is in hours of working time, like a task's duration.
CREATE TABLE task_dependencies (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    workspace_id UUID NOT NULL REFERENCES workspaces(id),
    predecessor_id UUID NOT NULL REFERENCES tasks(id),
    successor_id UUID NOT NULL REFERENCES tasks(id),
    type DEPENDENCY_TYPE NOT NULL DEFAULT 'finish_to_start',
    lag_hours NUMERIC(8, 2) NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT task_dependencies_not_self CHECK (predecessor_id <> successor_id)
);

CREATE UNIQUE INDEX task_dependencies_key ON task_dependencies (predecessor_id, successor_id, type)
WHERE deleted_at IS NULL;
CREATE INDEX task_dependencies_successor_id_idx ON task_dependencies (successor_id);

-- One tag list per workspace, shared by tasks and (later) transactions.
CREATE TABLE tags (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    workspace_id UUID NOT NULL REFERENCES workspaces(id),
    name TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX tags_name_key ON tags (workspace_id, lower(name)) WHERE deleted_at IS NULL;

CREATE TABLE task_tags (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    task_id UUID NOT NULL REFERENCES tasks(id),
    tag_id UUID NOT NULL REFERENCES tags(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX task_tags_key ON task_tags (task_id, tag_id) WHERE deleted_at IS NULL;
CREATE INDEX task_tags_tag_id_idx ON task_tags (tag_id);

-- The link between a task and a work item or issue in another system, such as Azure DevOps or GitHub.
CREATE TABLE external_links (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    workspace_id UUID NOT NULL REFERENCES workspaces(id),
    task_id UUID NOT NULL REFERENCES tasks(id),
    provider TEXT NOT NULL,
    external_id TEXT NOT NULL,
    url TEXT NOT NULL,
    last_synced_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX external_links_key ON external_links (workspace_id, provider, external_id)
WHERE deleted_at IS NULL;
CREATE INDEX external_links_task_id_idx ON external_links (task_id);

-- A running timer has is_running set and no duration. Stopping it fills the duration.
CREATE TABLE time_entries (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    workspace_id UUID NOT NULL REFERENCES workspaces(id),
    user_id UUID NOT NULL REFERENCES users(id),
    task_id UUID REFERENCES tasks(id),
    description TEXT NOT NULL DEFAULT '',
    started_at TIMESTAMPTZ NOT NULL,
    duration INTERVAL,
    is_running BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT time_entries_running_has_no_duration CHECK (is_running = (duration IS NULL))
);

CREATE UNIQUE INDEX time_entries_one_running_per_user ON time_entries (user_id)
WHERE is_running AND deleted_at IS NULL;
CREATE INDEX time_entries_task_id_idx ON time_entries (task_id);
CREATE INDEX time_entries_user_started_idx ON time_entries (user_id, started_at);

-- A working week. With no user it is the workspace default; with a user it is that member's override.
CREATE TABLE working_weeks (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    workspace_id UUID NOT NULL REFERENCES workspaces(id),
    user_id UUID REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX working_weeks_workspace_default_key ON working_weeks (workspace_id)
WHERE user_id IS NULL AND deleted_at IS NULL;
CREATE UNIQUE INDEX working_weeks_user_key ON working_weeks (workspace_id, user_id)
WHERE user_id IS NOT NULL AND deleted_at IS NULL;

-- The working hours of each weekday (1 is Monday, 7 is Sunday). A day with no row is not a working day.
CREATE TABLE working_week_days (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    working_week_id UUID NOT NULL REFERENCES working_weeks(id),
    weekday SMALLINT NOT NULL,
    working_hours NUMERIC(4, 2) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT working_week_days_weekday_range CHECK (weekday BETWEEN 1 AND 7),
    CONSTRAINT working_week_days_hours_range CHECK (working_hours > 0 AND working_hours <= 24)
);

CREATE UNIQUE INDEX working_week_days_key ON working_week_days (working_week_id, weekday)
WHERE deleted_at IS NULL;

CREATE TABLE holidays (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    workspace_id UUID NOT NULL REFERENCES workspaces(id),
    holiday_date DATE NOT NULL,
    name TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX holidays_key ON holidays (workspace_id, holiday_date) WHERE deleted_at IS NULL;

CREATE TABLE leaves (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    workspace_id UUID NOT NULL REFERENCES workspaces(id),
    user_id UUID NOT NULL REFERENCES users(id),
    starts_at TIMESTAMPTZ NOT NULL,
    ends_at TIMESTAMPTZ NOT NULL,
    note TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT leaves_end_after_start CHECK (ends_at >= starts_at)
);

CREATE INDEX leaves_user_id_idx ON leaves (user_id, starts_at);

CREATE TRIGGER users_set_updated_at BEFORE UPDATE ON users
FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER workspaces_set_updated_at BEFORE UPDATE ON workspaces
FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER workspace_members_set_updated_at BEFORE UPDATE ON workspace_members
FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER statuses_set_updated_at BEFORE UPDATE ON statuses
FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER tasks_set_updated_at BEFORE UPDATE ON tasks
FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER task_dependencies_set_updated_at BEFORE UPDATE ON task_dependencies
FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER tags_set_updated_at BEFORE UPDATE ON tags
FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER task_tags_set_updated_at BEFORE UPDATE ON task_tags
FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER external_links_set_updated_at BEFORE UPDATE ON external_links
FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER time_entries_set_updated_at BEFORE UPDATE ON time_entries
FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER working_weeks_set_updated_at BEFORE UPDATE ON working_weeks
FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER working_week_days_set_updated_at BEFORE UPDATE ON working_week_days
FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER holidays_set_updated_at BEFORE UPDATE ON holidays
FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER leaves_set_updated_at BEFORE UPDATE ON leaves
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- +goose Down

DROP TABLE leaves;
DROP TABLE holidays;
DROP TABLE working_week_days;
DROP TABLE working_weeks;
DROP TABLE time_entries;
DROP TABLE external_links;
DROP TABLE task_tags;
DROP TABLE tags;
DROP TABLE task_dependencies;
DROP TABLE tasks;
DROP TABLE statuses;
DROP TABLE workspace_members;
DROP TABLE workspaces;
DROP TABLE users;

DROP TYPE DEPENDENCY_TYPE;
DROP TYPE TASK_PRIORITY;
DROP TYPE STATUS_CATEGORY;

DROP FUNCTION set_updated_at();
