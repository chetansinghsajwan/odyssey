-- +goose Up

-- A project can sit inside another project. The foreign key carries the workspace, like the one
-- from a task to its project, so a project can never sit inside a project of another workspace.
-- The service refuses a loop, which the database cannot.
ALTER TABLE projects ADD COLUMN parent_id UUID;
ALTER TABLE projects
ADD CONSTRAINT projects_parent_fkey
    FOREIGN KEY (parent_id, workspace_id) REFERENCES projects(id, workspace_id);
ALTER TABLE projects ADD CONSTRAINT projects_not_own_parent CHECK (parent_id <> id);
CREATE INDEX projects_parent_id_idx ON projects (parent_id) WHERE parent_id IS NOT NULL;

-- +goose Down

DROP INDEX projects_parent_id_idx;
ALTER TABLE projects DROP CONSTRAINT projects_not_own_parent;
ALTER TABLE projects DROP CONSTRAINT projects_parent_fkey;
ALTER TABLE projects DROP COLUMN parent_id;
