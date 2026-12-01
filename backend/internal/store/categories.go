package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// ErrCategoryNotFound is returned when a category does not exist, is soft
// deleted, or belongs to another user.
var ErrCategoryNotFound = errors.New("category not found")

// Category is a category row in the API shape (docs/assets/api.md).
type Category struct {
	ID               string  `json:"id"`
	Name             string  `json:"name"`
	ParentID         *string `json:"parentId"`
	OwnerType        string  `json:"ownerType"`
	OwnerUserID      *string `json:"ownerUserId"`
	OwnerHouseholdID *string `json:"ownerHouseholdId"`
}

// CategoryFields are the writable columns shared by create and update.
type CategoryFields struct {
	Name     string
	ParentID *string
}

const categoryColumns = `id, name, parent_id, owner_type, owner_user_id, owner_household_id`

type categoryRow struct {
	id               string
	name             string
	parentID         sql.NullString
	ownerType        string
	ownerUserID      sql.NullString
	ownerHouseholdID sql.NullString
}

func (r *categoryRow) dests() []any {
	return []any{
		&r.id, &r.name, &r.parentID, &r.ownerType, &r.ownerUserID, &r.ownerHouseholdID,
	}
}

func (r *categoryRow) category() Category {
	return Category{
		ID:               r.id,
		Name:             r.name,
		ParentID:         stringPtr(r.parentID),
		OwnerType:        r.ownerType,
		OwnerUserID:      stringPtr(r.ownerUserID),
		OwnerHouseholdID: stringPtr(r.ownerHouseholdID),
	}
}

// ListCategories returns the caller's personal categories, alphabetical, plus
// the total count for pagination.
func (s *Store) ListCategories(ctx context.Context, userID string, limit, offset int) ([]Category, int64, error) {
	query := `SELECT ` + categoryColumns + `, count(*) OVER()
		FROM categories
		WHERE owner_type = 'user' AND owner_user_id = $1 AND deleted_at IS NULL
		ORDER BY lower(name), id
		LIMIT $2 OFFSET $3`

	rows, err := s.pool.Query(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list categories: %w", err)
	}
	defer rows.Close()

	categories := make([]Category, 0, limit)
	var total int64
	for rows.Next() {
		var row categoryRow
		var count int64
		if err := rows.Scan(append(row.dests(), &count)...); err != nil {
			return nil, 0, fmt.Errorf("scan category: %w", err)
		}
		categories = append(categories, row.category())
		total = count
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list categories: %w", err)
	}
	return categories, total, nil
}

// GetCategory returns one of the caller's categories.
func (s *Store) GetCategory(ctx context.Context, userID, id string) (Category, error) {
	query := `SELECT ` + categoryColumns + `
		FROM categories
		WHERE id = $1 AND owner_type = 'user' AND owner_user_id = $2
		  AND deleted_at IS NULL`

	var row categoryRow
	err := s.pool.QueryRow(ctx, query, id, userID).Scan(row.dests()...)
	if errors.Is(err, pgx.ErrNoRows) {
		return Category{}, ErrCategoryNotFound
	}
	if err != nil {
		return Category{}, fmt.Errorf("get category: %w", err)
	}
	return row.category(), nil
}

// CreateCategory inserts a personal category owned by userID.
func (s *Store) CreateCategory(ctx context.Context, userID string, f CategoryFields) (Category, error) {
	query := `INSERT INTO categories (name, parent_id, owner_type, owner_user_id)
		VALUES ($1, $2, 'user', $3)
		RETURNING ` + categoryColumns

	var row categoryRow
	err := s.pool.QueryRow(ctx, query, f.Name, f.ParentID, userID).Scan(row.dests()...)
	if err != nil {
		return Category{}, fmt.Errorf("create category: %w", err)
	}
	return row.category(), nil
}

// UpdateCategory replaces the writable columns of one of the caller's personal
// categories.
func (s *Store) UpdateCategory(ctx context.Context, userID, id string, f CategoryFields) (Category, error) {
	query := `UPDATE categories SET
			name      = $3,
			parent_id = $4
		WHERE id = $1 AND owner_type = 'user' AND owner_user_id = $2
		  AND deleted_at IS NULL
		RETURNING ` + categoryColumns

	var row categoryRow
	err := s.pool.QueryRow(ctx, query, id, userID, f.Name, f.ParentID).Scan(row.dests()...)
	if errors.Is(err, pgx.ErrNoRows) {
		return Category{}, ErrCategoryNotFound
	}
	if err != nil {
		return Category{}, fmt.Errorf("update category: %w", err)
	}
	return row.category(), nil
}

// DeleteCategory soft deletes a category and clears category_id on its
// transactions, keeping the money rows intact.
func (s *Store) DeleteCategory(ctx context.Context, userID, id string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin delete category: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx, `UPDATE categories
		SET deleted_at = now()
		WHERE id = $1 AND owner_type = 'user' AND owner_user_id = $2
		  AND deleted_at IS NULL`, id, userID)
	if err != nil {
		return fmt.Errorf("delete category: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrCategoryNotFound
	}

	if _, err := tx.Exec(ctx, `UPDATE transactions
		SET category_id = NULL, updated_at = now()
		WHERE category_id = $1 AND deleted_at IS NULL`, id); err != nil {
		return fmt.Errorf("clear category on transactions: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit delete category: %w", err)
	}
	return nil
}
