package mood

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// maxListed is the most entries List returns. shortcut: no paging, add it when a range holds more
// than this.
const maxListed = 1000

// entryColumns are the columns of an entry row, in the order scanEntry reads them.
const entryColumns = `id, level, note, logged_at, updated_at`

// scanEntry reads one row of entryColumns.
func scanEntry(row pgx.Row) (Entry, error) {
	var entry Entry

	err := row.Scan(&entry.ID, &entry.Level, &entry.Note, &entry.LoggedAt, &entry.UpdatedAt)

	return entry, err
}

// List returns the user's entries of the workspace, the newest first. From keeps the entries at or
// after it and to keeps the entries before it; nil leaves that end open.
func (s *Service) List(ctx context.Context, workspaceID, userID uuid.UUID, from, to *time.Time) ([]Entry, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+entryColumns+`
		FROM mood_entries
		WHERE workspace_id = $1 AND user_id = $2 AND deleted_at IS NULL
			AND ($3::timestamptz IS NULL OR logged_at >= $3)
			AND ($4::timestamptz IS NULL OR logged_at < $4)
		ORDER BY logged_at DESC, id DESC
		LIMIT $5`,
		workspaceID, userID, from, to, maxListed,
	)
	if err != nil {
		return nil, fmt.Errorf("list the mood entries: %w", err)
	}
	defer rows.Close()

	list := []Entry{}

	for rows.Next() {
		entry, err := scanEntry(rows)
		if err != nil {
			return nil, fmt.Errorf("read a mood entry: %w", err)
		}

		list = append(list, entry)
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("list the mood entries: %w", err)
	}

	return list, nil
}
