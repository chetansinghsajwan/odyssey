-- +goose Up

-- Several timers may run at once, and a running timer may be paused. A paused timer keeps
-- is_running and has paused_at set. paused_seconds holds the length of its earlier pauses, so its
-- tracked time is COALESCE(paused_at, now()) - started_at - paused_seconds.
DROP INDEX time_entries_one_running_per_user;

ALTER TABLE time_entries
ADD COLUMN paused_at TIMESTAMPTZ,
ADD COLUMN paused_seconds BIGINT NOT NULL DEFAULT 0,
ADD CONSTRAINT time_entries_only_running_pauses CHECK (paused_at IS NULL OR is_running),
ADD CONSTRAINT time_entries_paused_seconds_not_negative CHECK (paused_seconds >= 0);

-- +goose Down

-- Only one timer per user may run again: stop all but the newest, then fold the pauses of the one
-- left into its start, since the columns that hold them go away.
UPDATE time_entries AS t
SET
    is_running = FALSE, paused_at = NULL,
    duration
    = greatest(
        coalesce(paused_at, now()) - started_at - paused_seconds * INTERVAL '1 second',
        INTERVAL '1 second'
    )
WHERE is_running AND deleted_at IS NULL AND EXISTS (
    SELECT 1 FROM time_entries AS n
    WHERE
        n.user_id = t.user_id AND n.is_running AND n.deleted_at IS NULL
        AND (n.started_at, n.id) > (t.started_at, t.id)
);

UPDATE time_entries
SET
    started_at
    = started_at + paused_seconds * INTERVAL '1 second' + coalesce(now() - paused_at, INTERVAL '0')
WHERE is_running;

ALTER TABLE time_entries
DROP CONSTRAINT time_entries_paused_seconds_not_negative,
DROP CONSTRAINT time_entries_only_running_pauses,
DROP COLUMN paused_seconds,
DROP COLUMN paused_at;

CREATE UNIQUE INDEX time_entries_one_running_per_user ON time_entries (user_id)
WHERE is_running AND deleted_at IS NULL;
