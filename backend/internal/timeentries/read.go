package timeentries

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// maxListed is the most entries List returns. Time piles up without end, so a range that holds
// more is cut to the newest entries. shortcut: no paging, add it when a range holds more than this.
const maxListed = 500

// entryColumns are the columns of an entry row, in the order scanEntry reads them.
const entryColumns = `id, task_id, project_id, description, started_at, EXTRACT(EPOCH FROM duration)::bigint, is_running, paused_at, paused_seconds, created_at, updated_at`

// scanEntry reads one row of entryColumns.
func scanEntry(row pgx.Row) (Entry, error) {
	var entry Entry

	err := row.Scan(
		&entry.ID, &entry.TaskID, &entry.ProjectID, &entry.Description, &entry.StartedAt,
		&entry.DurationSeconds, &entry.IsRunning, &entry.PausedAt, &entry.PausedSeconds, &entry.CreatedAt, &entry.UpdatedAt,
	)

	return entry, err
}

// List returns the user's entries of the workspace, the newest first. From keeps the entries that
// start at or after it and to keeps the entries that start before it; nil leaves that end open.
// The running timers are always returned, whatever the range.
func (s *Service) List(ctx context.Context, workspaceID, userID uuid.UUID, from, to *time.Time) ([]Entry, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+entryColumns+`
		FROM time_entries
		WHERE workspace_id = $1 AND user_id = $2 AND deleted_at IS NULL
			AND (is_running
				OR (($3::timestamptz IS NULL OR started_at >= $3)
					AND ($4::timestamptz IS NULL OR started_at < $4)))
		ORDER BY started_at DESC, id DESC
		LIMIT $5`,
		workspaceID, userID, from, to, maxListed,
	)
	if err != nil {
		return nil, fmt.Errorf("list the time entries: %w", err)
	}
	defer rows.Close()

	list := []Entry{}

	for rows.Next() {
		entry, err := scanEntry(rows)
		if err != nil {
			return nil, fmt.Errorf("read a time entry: %w", err)
		}

		list = append(list, entry)
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("list the time entries: %w", err)
	}

	return list, nil
}
