package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Household membership roles (docs/assets/architecture.md).
const (
	RoleOwner  = "owner"
	RoleAdmin  = "admin"
	RoleMember = "member"
)

// OwnerType values for accounts, categories and investments.
const (
	OwnerTypeUser      = "user"
	OwnerTypeHousehold = "household"
)

var (
	// ErrHouseholdNotFound is returned when a household id does not exist.
	ErrHouseholdNotFound = errors.New("household not found")
	// ErrNotHouseholdMember is returned when a user has no membership row for a household.
	ErrNotHouseholdMember = errors.New("not a household member")
	// ErrHouseholdHasAccounts is returned when deleting a household that still owns active accounts.
	ErrHouseholdHasAccounts = errors.New("household still owns shared accounts")
	// ErrUserNotFound is returned when looking up a user by email finds no row.
	ErrUserNotFound = errors.New("user not found")
	// ErrMemberAlreadyExists is returned when adding a user who is already in the household.
	ErrMemberAlreadyExists = errors.New("user is already a member of this household")
	// ErrMemberNotFound is returned when updating or removing a non-existent membership.
	ErrMemberNotFound = errors.New("household member not found")
	// ErrLastHouseholdOwner is returned when an operation would leave a household with zero owners.
	ErrLastHouseholdOwner = errors.New("household must have at least one owner")
)

// OwnerScope identifies either a user's personal space or a shared household.
type OwnerScope struct {
	OwnerType string
	OwnerID   string
}

// UserScope returns a personal owner scope for userID.
func UserScope(userID string) OwnerScope {
	return OwnerScope{OwnerType: OwnerTypeUser, OwnerID: userID}
}

// HouseholdScope returns a shared owner scope for householdID.
func HouseholdScope(householdID string) OwnerScope {
	return OwnerScope{OwnerType: OwnerTypeHousehold, OwnerID: householdID}
}

// OwnerColumns converts a scope into the (owner_type, owner_user_id, owner_household_id)
// triple stored on accounts and categories.
func (o OwnerScope) OwnerColumns() (string, *string, *string) {
	if o.OwnerType == OwnerTypeHousehold {
		id := o.OwnerID
		return OwnerTypeHousehold, nil, &id
	}
	id := o.OwnerID
	return OwnerTypeUser, &id, nil
}

// ScopeFromColumns builds an OwnerScope from owner_type and the nullable owner FK columns.
func ScopeFromColumns(ownerType string, ownerUserID, ownerHouseholdID *string) OwnerScope {
	if ownerType == OwnerTypeHousehold && ownerHouseholdID != nil {
		return HouseholdScope(*ownerHouseholdID)
	}
	if ownerUserID != nil {
		return UserScope(*ownerUserID)
	}
	return OwnerScope{OwnerType: ownerType}
}

// Household is a household row in the API shape (docs/assets/api.md).
type Household struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedBy string    `json:"createdBy"`
	Role      string    `json:"role,omitempty"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`
}

// MemberUser is the public user summary embedded on HouseholdMember responses.
type MemberUser struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	DisplayName string `json:"displayName"`
}

// HouseholdMember is a membership row joined with its user summary.
type HouseholdMember struct {
	HouseholdID string     `json:"householdId"`
	UserID      string     `json:"userId"`
	Role        string     `json:"role"`
	User        MemberUser `json:"user"`
	CreatedAt   time.Time  `json:"-"`
}

// ListHouseholds returns the households the caller belongs to, alphabetical by name.
func (s *Store) ListHouseholds(ctx context.Context, userID string, limit, offset int) ([]Household, int64, error) {
	const query = `
		SELECT h.id, h.name, h.created_by, hm.role, h.created_at, h.updated_at, count(*) OVER()
		FROM households h
		JOIN household_members hm ON hm.household_id = h.id
		WHERE hm.user_id = $1
		ORDER BY lower(h.name), h.id
		LIMIT $2 OFFSET $3`

	rows, err := s.pool.Query(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list households: %w", err)
	}
	defer rows.Close()

	list := make([]Household, 0, limit)
	var total int64
	for rows.Next() {
		var h Household
		var count int64
		if err := rows.Scan(&h.ID, &h.Name, &h.CreatedBy, &h.Role, &h.CreatedAt, &h.UpdatedAt, &count); err != nil {
			return nil, 0, fmt.Errorf("scan household: %w", err)
		}
		list = append(list, h)
		total = count
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list households: %w", err)
	}
	return list, total, nil
}

// GetHousehold returns a household by id (without checking membership).
func (s *Store) GetHousehold(ctx context.Context, id string) (Household, error) {
	const query = `
		SELECT id, name, created_by, created_at, updated_at
		FROM households
		WHERE id = $1`

	var h Household
	err := s.pool.QueryRow(ctx, query, id).
		Scan(&h.ID, &h.Name, &h.CreatedBy, &h.CreatedAt, &h.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Household{}, ErrHouseholdNotFound
	}
	if err != nil {
		return Household{}, fmt.Errorf("get household: %w", err)
	}
	return h, nil
}

// GetHouseholdRole returns userID's role in householdID, or ErrNotHouseholdMember.
func (s *Store) GetHouseholdRole(ctx context.Context, householdID, userID string) (string, error) {
	const query = `
		SELECT role
		FROM household_members
		WHERE household_id = $1 AND user_id = $2`

	var role string
	err := s.pool.QueryRow(ctx, query, householdID, userID).Scan(&role)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotHouseholdMember
	}
	if err != nil {
		return "", fmt.Errorf("get household role: %w", err)
	}
	return role, nil
}

// CreateHousehold creates a household and inserts userID as its initial owner.
func (s *Store) CreateHousehold(ctx context.Context, userID, name string) (Household, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Household{}, fmt.Errorf("begin create household: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var h Household
	err = tx.QueryRow(ctx, `
		INSERT INTO households (name, created_by)
		VALUES ($1, $2)
		RETURNING id, name, created_by, created_at, updated_at`,
		name, userID,
	).Scan(&h.ID, &h.Name, &h.CreatedBy, &h.CreatedAt, &h.UpdatedAt)
	if err != nil {
		return Household{}, fmt.Errorf("create household: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO household_members (household_id, user_id, role)
		VALUES ($1, $2, $3)`,
		h.ID, userID, RoleOwner,
	); err != nil {
		return Household{}, fmt.Errorf("create household owner: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return Household{}, fmt.Errorf("commit create household: %w", err)
	}
	h.Role = RoleOwner
	return h, nil
}

// UpdateHousehold renames an existing household.
func (s *Store) UpdateHousehold(ctx context.Context, id, name string) (Household, error) {
	const query = `
		UPDATE households
		SET name = $2, updated_at = now()
		WHERE id = $1
		RETURNING id, name, created_by, created_at, updated_at`

	var h Household
	err := s.pool.QueryRow(ctx, query, id, name).
		Scan(&h.ID, &h.Name, &h.CreatedBy, &h.CreatedAt, &h.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Household{}, ErrHouseholdNotFound
	}
	if err != nil {
		return Household{}, fmt.Errorf("update household: %w", err)
	}
	return h, nil
}

// DeleteHousehold removes a household if it owns no active shared accounts.
func (s *Store) DeleteHousehold(ctx context.Context, id string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin delete household: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var lockedID string
	err = tx.QueryRow(ctx, `SELECT id FROM households WHERE id = $1 FOR UPDATE`, id).Scan(&lockedID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrHouseholdNotFound
	}
	if err != nil {
		return fmt.Errorf("lock household: %w", err)
	}

	var hasAccounts bool
	err = tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM accounts
			WHERE owner_type = 'household' AND owner_household_id = $1 AND deleted_at IS NULL
		)`, id).Scan(&hasAccounts)
	if err != nil {
		return fmt.Errorf("check household accounts: %w", err)
	}
	if hasAccounts {
		return ErrHouseholdHasAccounts
	}

	if _, err := tx.Exec(ctx, `DELETE FROM households WHERE id = $1`, id); err != nil {
		return fmt.Errorf("delete household: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit delete household: %w", err)
	}
	return nil
}

// ListHouseholdMembers returns the members of householdID ordered by role then name.
func (s *Store) ListHouseholdMembers(ctx context.Context, householdID string, limit, offset int) ([]HouseholdMember, int64, error) {
	const query = `
		SELECT hm.household_id, hm.user_id, hm.role, hm.created_at,
		       u.id, u.email, COALESCE(u.display_name, ''),
		       count(*) OVER()
		FROM household_members hm
		JOIN users u ON u.id = hm.user_id
		WHERE hm.household_id = $1
		ORDER BY CASE hm.role WHEN 'owner' THEN 0 WHEN 'admin' THEN 1 ELSE 2 END,
		         lower(COALESCE(NULLIF(u.display_name, ''), u.email)),
		         u.id
		LIMIT $2 OFFSET $3`

	rows, err := s.pool.Query(ctx, query, householdID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list household members: %w", err)
	}
	defer rows.Close()

	list := make([]HouseholdMember, 0, limit)
	var total int64
	for rows.Next() {
		var m HouseholdMember
		var count int64
		if err := rows.Scan(
			&m.HouseholdID, &m.UserID, &m.Role, &m.CreatedAt,
			&m.User.ID, &m.User.Email, &m.User.DisplayName,
			&count,
		); err != nil {
			return nil, 0, fmt.Errorf("scan household member: %w", err)
		}
		list = append(list, m)
		total = count
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list household members: %w", err)
	}
	return list, total, nil
}

// AddHouseholdMemberByEmail adds an existing user (matched case-insensitively by email)
// to householdID with the given role.
func (s *Store) AddHouseholdMemberByEmail(ctx context.Context, householdID, email, role string) (HouseholdMember, error) {
	var user MemberUser
	err := s.pool.QueryRow(ctx, `
		SELECT id, email, COALESCE(display_name, '')
		FROM users
		WHERE lower(email) = lower($1)`, email,
	).Scan(&user.ID, &user.Email, &user.DisplayName)
	if errors.Is(err, pgx.ErrNoRows) {
		return HouseholdMember{}, ErrUserNotFound
	}
	if err != nil {
		return HouseholdMember{}, fmt.Errorf("lookup user by email: %w", err)
	}

	var m HouseholdMember
	err = s.pool.QueryRow(ctx, `
		INSERT INTO household_members (household_id, user_id, role)
		VALUES ($1, $2, $3)
		RETURNING household_id, user_id, role, created_at`,
		householdID, user.ID, role,
	).Scan(&m.HouseholdID, &m.UserID, &m.Role, &m.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return HouseholdMember{}, ErrMemberAlreadyExists
		}
		return HouseholdMember{}, fmt.Errorf("add household member: %w", err)
	}
	m.User = user
	return m, nil
}

// UpdateHouseholdMemberRole updates targetUserID's role in householdID while
// preserving the invariant that at least one owner remains.
func (s *Store) UpdateHouseholdMemberRole(ctx context.Context, householdID, targetUserID, role string) (HouseholdMember, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return HouseholdMember{}, fmt.Errorf("begin update member role: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	currentRole, ownerCount, err := lockHouseholdMembers(ctx, tx, householdID, targetUserID)
	if err != nil {
		return HouseholdMember{}, err
	}
	if currentRole == RoleOwner && role != RoleOwner && ownerCount <= 1 {
		return HouseholdMember{}, ErrLastHouseholdOwner
	}

	var m HouseholdMember
	err = tx.QueryRow(ctx, `
		UPDATE household_members hm
		SET role = $3
		FROM users u
		WHERE hm.household_id = $1 AND hm.user_id = $2 AND u.id = hm.user_id
		RETURNING hm.household_id, hm.user_id, hm.role, hm.created_at,
		          u.id, u.email, COALESCE(u.display_name, '')`,
		householdID, targetUserID, role,
	).Scan(
		&m.HouseholdID, &m.UserID, &m.Role, &m.CreatedAt,
		&m.User.ID, &m.User.Email, &m.User.DisplayName,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return HouseholdMember{}, ErrMemberNotFound
	}
	if err != nil {
		return HouseholdMember{}, fmt.Errorf("update household member role: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return HouseholdMember{}, fmt.Errorf("commit update member role: %w", err)
	}
	return m, nil
}

// RemoveHouseholdMember removes targetUserID from householdID unless they are
// the household's last owner.
func (s *Store) RemoveHouseholdMember(ctx context.Context, householdID, targetUserID string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin remove member: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	currentRole, ownerCount, err := lockHouseholdMembers(ctx, tx, householdID, targetUserID)
	if err != nil {
		return err
	}
	if currentRole == RoleOwner && ownerCount <= 1 {
		return ErrLastHouseholdOwner
	}

	tag, err := tx.Exec(ctx, `
		DELETE FROM household_members
		WHERE household_id = $1 AND user_id = $2`,
		householdID, targetUserID,
	)
	if err != nil {
		return fmt.Errorf("remove household member: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrMemberNotFound
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit remove member: %w", err)
	}
	return nil
}

func lockHouseholdMembers(ctx context.Context, tx pgx.Tx, householdID, targetUserID string) (string, int, error) {
	rows, err := tx.Query(ctx, `
		SELECT user_id, role
		FROM household_members
		WHERE household_id = $1
		FOR UPDATE`, householdID)
	if err != nil {
		return "", 0, fmt.Errorf("lock household members: %w", err)
	}
	defer rows.Close()

	var (
		found      bool
		targetRole string
		ownerCount int
	)
	for rows.Next() {
		var uid, r string
		if err := rows.Scan(&uid, &r); err != nil {
			return "", 0, fmt.Errorf("scan locked member: %w", err)
		}
		if r == RoleOwner {
			ownerCount++
		}
		if uid == targetUserID {
			found = true
			targetRole = r
		}
	}
	if err := rows.Err(); err != nil {
		return "", 0, fmt.Errorf("lock household members: %w", err)
	}
	if !found {
		return "", 0, ErrMemberNotFound
	}
	return targetRole, ownerCount, nil
}
