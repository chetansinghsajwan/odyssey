package notes

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/chetansinghsajwan/odyssey/backend/internal/dbx"

	"github.com/google/uuid"
)

// maxBodyLength is the most characters a note has. The API schema has the same limit.
const maxBodyLength = 20000

// checkInput checks a note input and returns it with the body trimmed and the time filled in.
func checkInput(in NoteInput) (NoteInput, error) {
	in.Body = strings.TrimSpace(in.Body)
	if in.Body == "" {
		return in, invalid("The note is empty.")
	}

	if utf8.RuneCountInString(in.Body) > maxBodyLength {
		return in, invalid("A note must be at most %d characters.", maxBodyLength)
	}

	if in.NotedAt == nil {
		now := time.Now()
		in.NotedAt = &now
	}

	return in, nil
}

// Create writes a note for the user in the workspace.
func (s *Service) Create(ctx context.Context, workspaceID, userID uuid.UUID, in NoteInput) (Note, error) {
	in, err := checkInput(in)
	if err != nil {
		return Note{}, err
	}

	note, err := scanNote(s.pool.QueryRow(ctx,
		`INSERT INTO notes (workspace_id, author_id, body, noted_at)
		VALUES ($1, $2, $3, $4)
		RETURNING `+noteColumns,
		workspaceID, userID, in.Body, in.NotedAt,
	))
	if err != nil {
		return Note{}, fmt.Errorf("insert the note: %w", err)
	}

	return note, nil
}

// Update replaces the body and the time of one of the user's notes.
func (s *Service) Update(ctx context.Context, workspaceID, userID, noteID uuid.UUID, in NoteInput) (Note, error) {
	in, err := checkInput(in)
	if err != nil {
		return Note{}, err
	}

	note, err := scanNote(s.pool.QueryRow(ctx,
		`UPDATE notes SET body = $4, noted_at = $5
		WHERE id = $1 AND workspace_id = $2 AND author_id = $3 AND deleted_at IS NULL
		RETURNING `+noteColumns,
		noteID, workspaceID, userID, in.Body, in.NotedAt,
	))
	if dbx.IsNoRows(err) {
		return Note{}, notFound("The note does not exist.")
	}

	if err != nil {
		return Note{}, fmt.Errorf("update the note: %w", err)
	}

	return note, nil
}

// Delete removes one of the user's notes.
func (s *Service) Delete(ctx context.Context, workspaceID, userID, noteID uuid.UUID) error {
	tag, err := s.pool.Exec(ctx,
		`UPDATE notes SET deleted_at = now()
		WHERE id = $1 AND workspace_id = $2 AND author_id = $3 AND deleted_at IS NULL`,
		noteID, workspaceID, userID,
	)
	if err != nil {
		return fmt.Errorf("delete the note: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return notFound("The note does not exist.")
	}

	return nil
}
