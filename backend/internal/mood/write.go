package mood

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/chetansinghsajwan/odyssey/backend/internal/dbx"

	"github.com/google/uuid"
)

// maxNoteLength is the most characters a mood note has. The API schema has the same limit.
const maxNoteLength = 1000

// checkInput checks an entry input and returns it with the note trimmed and the time filled in.
func checkInput(in EntryInput) (EntryInput, error) {
	if in.Level < 1 || in.Level > 5 {
		return in, invalid("The mood must be from 1 to 5.")
	}

	in.Note = strings.TrimSpace(in.Note)
	if utf8.RuneCountInString(in.Note) > maxNoteLength {
		return in, invalid("The note must be at most %d characters.", maxNoteLength)
	}

	if in.LoggedAt == nil {
		now := time.Now()
		in.LoggedAt = &now
	}

	return in, nil
}

// Create logs a mood for the user in the workspace.
func (s *Service) Create(ctx context.Context, workspaceID, userID uuid.UUID, in EntryInput) (Entry, error) {
	in, err := checkInput(in)
	if err != nil {
		return Entry{}, err
	}

	entry, err := scanEntry(s.pool.QueryRow(ctx,
		`INSERT INTO mood_entries (workspace_id, user_id, level, note, logged_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING `+entryColumns,
		workspaceID, userID, in.Level, in.Note, in.LoggedAt,
	))
	if err != nil {
		return Entry{}, fmt.Errorf("insert the mood entry: %w", err)
	}

	return entry, nil
}

// Update replaces the level, note and time of one of the user's entries.
func (s *Service) Update(ctx context.Context, workspaceID, userID, entryID uuid.UUID, in EntryInput) (Entry, error) {
	in, err := checkInput(in)
	if err != nil {
		return Entry{}, err
	}

	entry, err := scanEntry(s.pool.QueryRow(ctx,
		`UPDATE mood_entries SET level = $4, note = $5, logged_at = $6
		WHERE id = $1 AND workspace_id = $2 AND user_id = $3 AND deleted_at IS NULL
		RETURNING `+entryColumns,
		entryID, workspaceID, userID, in.Level, in.Note, in.LoggedAt,
	))
	if dbx.IsNoRows(err) {
		return Entry{}, notFound("The mood entry does not exist.")
	}

	if err != nil {
		return Entry{}, fmt.Errorf("update the mood entry: %w", err)
	}

	return entry, nil
}

// Delete removes one of the user's entries.
func (s *Service) Delete(ctx context.Context, workspaceID, userID, entryID uuid.UUID) error {
	tag, err := s.pool.Exec(ctx,
		`UPDATE mood_entries SET deleted_at = now()
		WHERE id = $1 AND workspace_id = $2 AND user_id = $3 AND deleted_at IS NULL`,
		entryID, workspaceID, userID,
	)
	if err != nil {
		return fmt.Errorf("delete the mood entry: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return notFound("The mood entry does not exist.")
	}

	return nil
}
