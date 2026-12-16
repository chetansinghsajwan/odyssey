-- +goose Up

-- A project groups tasks, transactions and time entries. An archived project stays and can still
-- be linked to; a deleted one cannot. The unique (id, workspace_id) pair lets other tables point
-- at a project together with their own workspace, so a row can never use a project of another
-- workspace. The owner must be a member of the workspace, which a check cannot see, so the code
-- checks it.
CREATE TABLE projects (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    workspace_id UUID NOT NULL REFERENCES workspaces(id),
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'active',
    starts_on DATE,
    ends_on DATE,
    owner_id UUID REFERENCES users(id),
    color_index SMALLINT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT projects_workspace_key UNIQUE (id, workspace_id),
    CONSTRAINT projects_name_length CHECK (char_length(name) BETWEEN 1 AND 100),
    CONSTRAINT projects_description_length CHECK (char_length(description) <= 5000),
    CONSTRAINT projects_status_known CHECK (status IN ('active', 'archived')),
    CONSTRAINT projects_end_after_start CHECK (
        starts_on IS NULL OR ends_on IS NULL OR ends_on >= starts_on
    ),
    CONSTRAINT projects_color_index_range CHECK (color_index BETWEEN 1 AND 6)
);

CREATE UNIQUE INDEX projects_name_key ON projects (workspace_id, lower(name))
WHERE deleted_at IS NULL;
CREATE INDEX projects_owner_id_idx ON projects (owner_id);

CREATE TRIGGER projects_set_updated_at BEFORE UPDATE ON projects
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- A task, a transaction or a time entry has at most one project. The foreign key is not checked
-- while project_id is NULL.
ALTER TABLE tasks ADD COLUMN project_id UUID;
ALTER TABLE tasks
ADD CONSTRAINT tasks_project_fkey
    FOREIGN KEY (project_id, workspace_id)
    REFERENCES projects(id, workspace_id);
CREATE INDEX tasks_project_id_idx ON tasks (project_id) WHERE project_id IS NOT NULL;

ALTER TABLE transactions ADD COLUMN project_id UUID;
ALTER TABLE transactions
ADD CONSTRAINT transactions_project_fkey
    FOREIGN KEY (project_id, workspace_id)
    REFERENCES projects(id, workspace_id);
CREATE INDEX transactions_project_id_idx ON transactions (
    project_id
) WHERE project_id IS NOT NULL;

ALTER TABLE time_entries ADD COLUMN project_id UUID;
ALTER TABLE time_entries
ADD CONSTRAINT time_entries_project_fkey
    FOREIGN KEY (project_id, workspace_id)
    REFERENCES projects(id, workspace_id);
CREATE INDEX time_entries_project_id_idx ON time_entries (
    project_id
) WHERE project_id IS NOT NULL;

-- +goose Down

ALTER TABLE time_entries DROP COLUMN project_id;
ALTER TABLE transactions DROP COLUMN project_id;
ALTER TABLE tasks DROP COLUMN project_id;

DROP TABLE projects;
