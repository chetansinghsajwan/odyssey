package notes

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// maxListed is the most notes List returns. A journal grows without end, so a range that holds
// more is cut to the newest notes. shortcut: no paging, add it when a range holds more than this.
const maxListed = 500

// noteColumns are the columns of a note row, in the order scanNote reads them.
const noteColumns = `id, body, noted_at, created_at, updated_at`

// scanNote reads one row of noteColumns.
func scanNote(row pgx.Row) (Note, error) {
	var note Note

	err := row.Scan(&note.ID, &note.Body, &note.NotedAt, &note.CreatedAt, &note.UpdatedAt)

	return note, err
}

// List returns the user's notes of the workspace, the newest first. From keeps the notes at or
// after it and to keeps the notes before it; nil leaves that end open.
func (s *Service) List(ctx context.Context, workspaceID, userID uuid.UUID, from, to *time.Time) ([]Note, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+noteColumns+`
		FROM notes
		WHERE workspace_id = $1 AND author_id = $2 AND deleted_at IS NULL
			AND ($3::timestamptz IS NULL OR noted_at >= $3)
			AND ($4::timestamptz IS NULL OR noted_at < $4)
		ORDER BY noted_at DESC, id DESC
		LIMIT $5`,
		workspaceID, userID, from, to, maxListed,
	)
	if err != nil {
		return nil, fmt.Errorf("list the notes: %w", err)
	}
	defer rows.Close()

	list := []Note{}

	for rows.Next() {
		note, err := scanNote(rows)
		if err != nil {
			return nil, fmt.Errorf("read a note: %w", err)
		}

		list = append(list, note)
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("list the notes: %w", err)
	}

	return list, nil
}
