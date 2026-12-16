package finance

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/chetansinghsajwan/odyssey/backend/internal/dbx"

	"github.com/google/uuid"
)

// The longest texts and the longest tag list the service accepts. The API schema has the same
// limits. Lengths count characters, not bytes.
const (
	maxNameLength  = 100
	maxPayeeLength = 200
	maxNoteLength  = 5000
	maxTagIDs      = 50
)

// currencyCodePattern matches an ISO 4217 code written in capitals, such as INR.
var currencyCodePattern = regexp.MustCompile(`^[A-Z]{3}$`)

// workspaceCurrency returns the currency of the workspace, which an account, a budget or a report
// that names none uses.
func workspaceCurrency(ctx context.Context, q dbx.Querier, workspaceID uuid.UUID) (string, error) {
	var currencyCode string

	err := q.QueryRow(ctx,
		`SELECT currency_code FROM workspaces WHERE id = $1 AND deleted_at IS NULL`,
		workspaceID,
	).Scan(&currencyCode)
	if dbx.IsNoRows(err) {
		return "", notFound("The workspace does not exist.")
	}

	if err != nil {
		return "", fmt.Errorf("read the workspace currency: %w", err)
	}

	return currencyCode, nil
}

// resolveCurrencyCode trims and upper-cases a currency code, fills in the workspace's currency
// when it is empty and rejects anything that is not three letters.
func resolveCurrencyCode(ctx context.Context, q dbx.Querier, workspaceID uuid.UUID, code string) (string, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if code == "" {
		return workspaceCurrency(ctx, q, workspaceID)
	}

	if !currencyCodePattern.MatchString(code) {
		return "", invalid("The currency code must be three letters, such as INR.")
	}

	return code, nil
}

// checkAmount checks that an amount in minor units is above zero and not absurdly large.
func checkAmount(amountMinor int64) error {
	if amountMinor <= 0 {
		return invalid("The amount must be above zero.")
	}

	if amountMinor > maxAmountMinor {
		return invalid("The amount is too large.")
	}

	return nil
}

// checkLength checks that a text is at most max characters long. The label names the field in the
// message.
func checkLength(label, text string, max int) error {
	if utf8.RuneCountInString(text) > max {
		return invalid("The %s must be at most %d characters.", label, max)
	}

	return nil
}

// checkCategory checks that a category belongs to the workspace. A nil category is fine.
func checkCategory(ctx context.Context, q dbx.Querier, workspaceID uuid.UUID, categoryID *uuid.UUID) error {
	if categoryID == nil {
		return nil
	}

	found, err := dbx.Exists(ctx, q,
		`SELECT EXISTS (
			SELECT 1 FROM categories WHERE id = $1 AND workspace_id = $2 AND deleted_at IS NULL
		)`,
		*categoryID, workspaceID,
	)
	if err != nil {
		return err
	}

	if !found {
		return invalid("The category does not exist in this workspace.")
	}

	return nil
}

// checkProject checks that the project is a live project of the workspace. An archived project
// passes. It also takes a share lock on the project's row until the database transaction ends, so
// the project cannot be deleted before the row that names it is written.
func checkProject(ctx context.Context, q dbx.Querier, workspaceID uuid.UUID, projectID *uuid.UUID) error {
	if projectID == nil {
		return nil
	}

	var locked uuid.UUID

	err := q.QueryRow(ctx,
		`SELECT id FROM projects WHERE id = $1 AND workspace_id = $2 AND deleted_at IS NULL FOR SHARE`,
		*projectID, workspaceID,
	).Scan(&locked)
	if dbx.IsNoRows(err) {
		return invalid("The project does not exist in this workspace.")
	}

	if err != nil {
		return fmt.Errorf("check the project: %w", err)
	}

	return nil
}

// checkTags checks that every tag exists in the workspace.
func checkTags(ctx context.Context, q dbx.Querier, workspaceID uuid.UUID, tagIDs []uuid.UUID) error {
	if len(tagIDs) == 0 {
		return nil
	}

	var found int

	err := q.QueryRow(ctx,
		`SELECT count(*) FROM tags
		WHERE workspace_id = $1 AND deleted_at IS NULL AND id = ANY($2::uuid[])`,
		workspaceID, dbx.UUIDStrings(tagIDs),
	).Scan(&found)
	if err != nil {
		return fmt.Errorf("check the tags: %w", err)
	}

	if found != len(dbx.UniqueIDs(tagIDs)) {
		return invalid("A tag does not exist in this workspace.")
	}

	return nil
}

// parseUUIDs turns the text of a Postgres uuid array back into IDs.
func parseUUIDs(texts []string) ([]uuid.UUID, error) {
	ids := make([]uuid.UUID, 0, len(texts))

	for _, text := range texts {
		id, err := uuid.Parse(text)
		if err != nil {
			return nil, fmt.Errorf("read the ID %q: %w", text, err)
		}

		ids = append(ids, id)
	}

	return ids, nil
}
