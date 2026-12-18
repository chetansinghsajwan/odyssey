package projects

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/chetansinghsajwan/odyssey/backend/internal/dbx"

	"github.com/google/uuid"
)

// The size limits of the text a client sends. The API schema has the same limits.
const (
	// maxNameLength is the most characters a project name has.
	maxNameLength = 100

	// maxDescriptionLength is the most characters a project description has.
	maxDescriptionLength = 5000
)

// dateOnly cuts a time to its calendar date at midnight UTC.
func dateOnly(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// checkStatus checks that a status is active or archived.
func checkStatus(status string) error {
	if status != StatusActive && status != StatusArchived {
		return invalid("The status must be active or archived.")
	}

	return nil
}

// checkInput checks a project input against the rules that need no database, and returns it with
// the name trimmed, the status and color filled in and the dates cut to calendar dates.
func checkInput(in ProjectInput) (ProjectInput, error) {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		return in, invalid("The project needs a name.")
	}

	if utf8.RuneCountInString(in.Name) > maxNameLength {
		return in, invalid("The project name must be at most %d characters.", maxNameLength)
	}

	if utf8.RuneCountInString(in.Description) > maxDescriptionLength {
		return in, invalid("The description must be at most %d characters.", maxDescriptionLength)
	}

	if in.Status == "" {
		in.Status = StatusActive
	}

	err := checkStatus(in.Status)
	if err != nil {
		return in, err
	}

	if in.ColorIndex == 0 {
		in.ColorIndex = 1
	}

	if in.ColorIndex < 1 || in.ColorIndex > 6 {
		return in, invalid("The color index must be from 1 to 6.")
	}

	if in.StartsOn != nil {
		start := dateOnly(*in.StartsOn)
		in.StartsOn = &start
	}

	if in.EndsOn != nil {
		end := dateOnly(*in.EndsOn)
		in.EndsOn = &end
	}

	if in.StartsOn != nil && in.EndsOn != nil && in.EndsOn.Before(*in.StartsOn) {
		return in, invalid("The end date must not be before the start date.")
	}

	return in, nil
}

// checkOwner checks that the owner is a member of the workspace.
func checkOwner(ctx context.Context, q dbx.Querier, workspaceID uuid.UUID, ownerID *uuid.UUID) error {
	if ownerID == nil {
		return nil
	}

	isMember, err := dbx.Exists(ctx, q,
		`SELECT EXISTS (
			SELECT 1 FROM workspace_members
			WHERE workspace_id = $1 AND user_id = $2 AND deleted_at IS NULL
		)`,
		workspaceID, *ownerID,
	)
	if err != nil {
		return err
	}

	if !isMember {
		return invalid("The owner is not a member of this workspace.")
	}

	return nil
}

// checkParent checks that the parent is a live project of the workspace and that putting the
// project under it makes no loop: the parent is not the project, and the project is not one of the
// parent's ancestors. projectID is nil for a project that does not exist yet. The caller holds the
// workspace lock, so no other change can slip in between this check and the write.
func checkParent(ctx context.Context, q dbx.Querier, workspaceID uuid.UUID, projectID, parentID *uuid.UUID) error {
	if parentID == nil {
		return nil
	}

	isLive, err := dbx.Exists(ctx, q,
		`SELECT EXISTS (
			SELECT 1 FROM projects WHERE id = $1 AND workspace_id = $2 AND deleted_at IS NULL
		)`,
		*parentID, workspaceID,
	)
	if err != nil {
		return err
	}

	if !isLive {
		return invalid("The parent project does not exist in this workspace.")
	}

	if projectID == nil {
		return nil
	}

	if *parentID == *projectID {
		return invalid("A project cannot sit inside itself.")
	}

	isLoop, err := dbx.Exists(ctx, q,
		`WITH RECURSIVE ancestors AS (
			SELECT id, parent_id FROM projects WHERE id = $1 AND workspace_id = $2 AND deleted_at IS NULL
			UNION
			SELECT p.id, p.parent_id FROM projects p JOIN ancestors a ON p.id = a.parent_id
			WHERE p.deleted_at IS NULL
		)
		SELECT EXISTS (SELECT 1 FROM ancestors WHERE id = $3)`,
		*parentID, workspaceID, *projectID,
	)
	if err != nil {
		return err
	}

	if isLoop {
		return invalid("A project cannot sit inside one of its own sub-projects.")
	}

	return nil
}
