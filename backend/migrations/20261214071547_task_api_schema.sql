-- +goose Up

-- The time zone the workspace's working week is written in. A new workspace takes the zone of the
-- client that created it.
ALTER TABLE workspaces ADD COLUMN time_zone TEXT NOT NULL DEFAULT 'UTC';

-- When the working day starts, in the workspace's time zone. The day then lasts working_hours.
ALTER TABLE working_week_days ADD COLUMN start_time TIME NOT NULL DEFAULT '09:00';

-- +goose Down

ALTER TABLE working_week_days DROP COLUMN start_time;

ALTER TABLE workspaces DROP COLUMN time_zone;
