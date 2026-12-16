package finance

import (
	"context"
	"fmt"

	"github.com/chetansinghsajwan/odyssey/backend/internal/dbx"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// tagLink names the join table that links a kind of row to tags, with the statements that
// replace its links. Transactions and recurring rules each have one, over the same workspace tags.
type tagLink struct {
	// removeOthers soft-deletes the links of an owner whose tag is not in the list. It takes the
	// owner ID and the tag IDs.
	removeOthers string

	// addMissing adds the links the owner does not have yet. It takes the owner ID and the tag
	// IDs.
	addMissing string
}

// The tag links of the two kinds of row.
var (
	transactionTags = tagLink{
		removeOthers: `UPDATE transaction_tags SET deleted_at = now()
			WHERE transaction_id = $1 AND deleted_at IS NULL AND NOT (tag_id = ANY($2::uuid[]))`,
		addMissing: `INSERT INTO transaction_tags (transaction_id, tag_id)
			SELECT $1, unnest($2::uuid[])
			ON CONFLICT (transaction_id, tag_id) WHERE deleted_at IS NULL DO NOTHING`,
	}

	ruleTags = tagLink{
		removeOthers: `UPDATE recurring_rule_tags SET deleted_at = now()
			WHERE recurring_rule_id = $1 AND deleted_at IS NULL AND NOT (tag_id = ANY($2::uuid[]))`,
		addMissing: `INSERT INTO recurring_rule_tags (recurring_rule_id, tag_id)
			SELECT $1, unnest($2::uuid[])
			ON CONFLICT (recurring_rule_id, tag_id) WHERE deleted_at IS NULL DO NOTHING`,
	}
)

// setTags makes the tags of a row exactly the given ones: it removes the others and adds the
// missing ones.
func setTags(ctx context.Context, tx pgx.Tx, link tagLink, ownerID uuid.UUID, tagIDs []uuid.UUID) error {
	ids := dbx.UUIDStrings(dbx.UniqueIDs(tagIDs))

	_, err := tx.Exec(ctx, link.removeOthers, ownerID, ids)
	if err != nil {
		return fmt.Errorf("remove the old tags: %w", err)
	}

	_, err = tx.Exec(ctx, link.addMissing, ownerID, ids)
	if err != nil {
		return fmt.Errorf("add the new tags: %w", err)
	}

	return nil
}
