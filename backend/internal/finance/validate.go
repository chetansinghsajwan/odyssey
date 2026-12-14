package finance

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"
)

// currencyCodePattern matches an ISO 4217 code written in capitals, such as INR.
var currencyCodePattern = regexp.MustCompile(`^[A-Z]{3}$`)

// normalizeCurrencyCode trims and upper-cases a currency code, fills in INR when it is empty and
// rejects anything that is not three letters.
func normalizeCurrencyCode(code string) (string, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if code == "" {
		return defaultCurrencyCode, nil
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

// exists runs a query that returns one boolean, and returns it.
func (s *Service) exists(ctx context.Context, query string, args ...any) (bool, error) {
	var found bool

	err := s.pool.QueryRow(ctx, query, args...).Scan(&found)
	if err != nil {
		return false, fmt.Errorf("check a row exists: %w", err)
	}

	return found, nil
}

// checkCategory checks that a category belongs to the workspace. A nil category is fine.
func (s *Service) checkCategory(ctx context.Context, workspaceID uuid.UUID, categoryID *uuid.UUID) error {
	if categoryID == nil {
		return nil
	}

	found, err := s.exists(ctx,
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

// checkTags checks that every tag exists in the workspace.
func (s *Service) checkTags(ctx context.Context, workspaceID uuid.UUID, tagIDs []uuid.UUID) error {
	if len(tagIDs) == 0 {
		return nil
	}

	var found int

	err := s.pool.QueryRow(ctx,
		`SELECT count(*) FROM tags
		WHERE workspace_id = $1 AND deleted_at IS NULL AND id = ANY($2::uuid[])`,
		workspaceID, uuidStrings(tagIDs),
	).Scan(&found)
	if err != nil {
		return fmt.Errorf("check the tags: %w", err)
	}

	if found != len(uniqueIDs(tagIDs)) {
		return invalid("A tag does not exist in this workspace.")
	}

	return nil
}

// uuidStrings returns the IDs as strings, which is how they are passed as a Postgres uuid array.
func uuidStrings(ids []uuid.UUID) []string {
	texts := make([]string, len(ids))
	for i, id := range ids {
		texts[i] = id.String()
	}

	return texts
}

// uniqueIDs returns the IDs with duplicates removed, in their first-seen order.
func uniqueIDs(ids []uuid.UUID) []uuid.UUID {
	seen := make(map[uuid.UUID]bool, len(ids))
	unique := make([]uuid.UUID, 0, len(ids))

	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			unique = append(unique, id)
		}
	}

	return unique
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
