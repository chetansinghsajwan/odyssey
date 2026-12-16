package finance

import (
	"context"
	"fmt"
	"strings"

	"github.com/chetansinghsajwan/odyssey/backend/internal/dbx"

	"github.com/google/uuid"
)

// Category groups transactions, such as Food and drink.
type Category struct {
	// ID is the category's primary key.
	ID uuid.UUID

	// Name is the name shown to the user.
	Name string

	// ColorIndex is which of the six chart colors the category uses, 1 to 6.
	ColorIndex int
}

// CategoryInput is what a client sends to create a category or replace all of its fields.
type CategoryInput struct {
	// Name is the name shown to the user. It must not be empty.
	Name string

	// ColorIndex is which of the six chart colors the category uses, 1 to 6.
	ColorIndex int
}

// checkCategoryInput validates a category and returns it with the name trimmed.
func checkCategoryInput(in CategoryInput) (CategoryInput, error) {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		return in, invalid("The category needs a name.")
	}

	err := checkLength("category name", in.Name, maxNameLength)
	if err != nil {
		return in, err
	}

	if in.ColorIndex < 1 || in.ColorIndex > 6 {
		return in, invalid("The color index must be from 1 to 6.")
	}

	return in, nil
}

// ListCategories returns the workspace's categories in the order they were made.
func (s *Service) ListCategories(ctx context.Context, workspaceID uuid.UUID) ([]Category, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, name, color_index
		FROM categories
		WHERE workspace_id = $1 AND deleted_at IS NULL
		ORDER BY created_at, id`,
		workspaceID,
	)
	if err != nil {
		return nil, fmt.Errorf("list the categories: %w", err)
	}
	defer rows.Close()

	categories := []Category{}

	for rows.Next() {
		var category Category

		err = rows.Scan(&category.ID, &category.Name, &category.ColorIndex)
		if err != nil {
			return nil, fmt.Errorf("read a category: %w", err)
		}

		categories = append(categories, category)
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("list the categories: %w", err)
	}

	return categories, nil
}

// CreateCategory adds a category to the workspace. Names are unique without regard to case.
func (s *Service) CreateCategory(ctx context.Context, workspaceID uuid.UUID, in CategoryInput) (Category, error) {
	in, err := checkCategoryInput(in)
	if err != nil {
		return Category{}, err
	}

	category := Category{Name: in.Name, ColorIndex: in.ColorIndex}

	err = s.pool.QueryRow(ctx,
		`INSERT INTO categories (workspace_id, name, color_index) VALUES ($1, $2, $3) RETURNING id`,
		workspaceID, category.Name, category.ColorIndex,
	).Scan(&category.ID)
	if dbx.IsUniqueViolation(err) {
		return Category{}, conflict("A category named %q already exists.", category.Name)
	}

	if err != nil {
		return Category{}, fmt.Errorf("insert the category: %w", err)
	}

	return category, nil
}

// UpdateCategory replaces a category's name and color.
func (s *Service) UpdateCategory(ctx context.Context, workspaceID, categoryID uuid.UUID, in CategoryInput) (Category, error) {
	in, err := checkCategoryInput(in)
	if err != nil {
		return Category{}, err
	}

	category := Category{ID: categoryID, Name: in.Name, ColorIndex: in.ColorIndex}

	err = s.pool.QueryRow(ctx,
		`UPDATE categories SET name = $3, color_index = $4
		WHERE id = $1 AND workspace_id = $2 AND deleted_at IS NULL
		RETURNING id`,
		categoryID, workspaceID, category.Name, category.ColorIndex,
	).Scan(&category.ID)
	if dbx.IsNoRows(err) {
		return Category{}, notFound("The category does not exist.")
	}

	if dbx.IsUniqueViolation(err) {
		return Category{}, conflict("A category named %q already exists.", category.Name)
	}

	if err != nil {
		return Category{}, fmt.Errorf("update the category: %w", err)
	}

	return category, nil
}

// DeleteCategory removes a category. Its transactions and recurring rules keep existing without a
// category, and its budget is removed.
func (s *Service) DeleteCategory(ctx context.Context, workspaceID, categoryID uuid.UUID) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin the category delete: %w", err)
	}

	// Rolling back after a commit is a no-op, so this only cleans up when an error returns early.
	defer func() { _ = tx.Rollback(ctx) }()

	result, err := tx.Exec(ctx,
		`UPDATE categories SET deleted_at = now()
		WHERE id = $1 AND workspace_id = $2 AND deleted_at IS NULL`,
		categoryID, workspaceID,
	)
	if err != nil {
		return fmt.Errorf("delete the category: %w", err)
	}

	if result.RowsAffected() == 0 {
		return notFound("The category does not exist.")
	}

	for _, statement := range []string{
		`UPDATE transactions SET category_id = NULL WHERE category_id = $1 AND deleted_at IS NULL`,
		`UPDATE recurring_rules SET category_id = NULL WHERE category_id = $1 AND deleted_at IS NULL`,
		`UPDATE budgets SET deleted_at = now() WHERE category_id = $1 AND deleted_at IS NULL`,
	} {
		_, err = tx.Exec(ctx, statement, categoryID)
		if err != nil {
			return fmt.Errorf("remove the category from what uses it: %w", err)
		}
	}

	err = tx.Commit(ctx)
	if err != nil {
		return fmt.Errorf("commit the category delete: %w", err)
	}

	return nil
}
