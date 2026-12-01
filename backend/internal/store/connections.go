package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

var (
	// ErrConnectionNotFound is returned when a connection does not exist or belongs
	// to another user.
	ErrConnectionNotFound = errors.New("connection not found")
	// ErrConnectionExists is returned when external_item_id is already registered.
	ErrConnectionExists = errors.New("connection already exists")
)

// Connection status values (docs/assets/database.md).
const (
	ConnectionStatusConnected    = "connected"
	ConnectionStatusSyncing      = "syncing"
	ConnectionStatusError        = "error"
	ConnectionStatusDisconnected = "disconnected"
)

// Connection is an open-finance institution link in the API shape (docs/assets/api.md).
type Connection struct {
	ID               string     `json:"id"`
	UserID           string     `json:"-"`
	Provider         string     `json:"provider"`
	ExternalItemID   string     `json:"externalItemId"`
	InstitutionName  *string    `json:"institutionName"`
	OwnerType        string     `json:"ownerType"`
	OwnerUserID      *string    `json:"ownerUserId"`
	OwnerHouseholdID *string    `json:"ownerHouseholdId"`
	Status           string     `json:"status"`
	LastSyncedAt     *time.Time `json:"lastSyncedAt"`
	DisconnectedAt   *time.Time `json:"disconnectedAt"`
	CreatedAt        time.Time  `json:"-"`
	UpdatedAt        time.Time  `json:"-"`
}

// ConnectionCreateFields are the inputs when registering a new connection.
type ConnectionCreateFields struct {
	UserID          string
	Provider        string
	ExternalItemID  string
	InstitutionName *string
	Scope           OwnerScope
}

// OwnerScope returns the destination owner scope for accounts and investments
// synced through this connection.
func (c Connection) OwnerScope() OwnerScope {
	return ScopeFromColumns(c.OwnerType, c.OwnerUserID, c.OwnerHouseholdID)
}

const connectionColumns = `id, user_id, provider, external_item_id, institution_name,
	owner_type, owner_user_id, owner_household_id, status,
	last_synced_at, disconnected_at, created_at, updated_at`

type connectionRow struct {
	id               string
	userID           string
	provider         string
	externalItemID   string
	institutionName  sql.NullString
	ownerType        string
	ownerUserID      sql.NullString
	ownerHouseholdID sql.NullString
	status           string
	lastSyncedAt     pgtype.Timestamptz
	disconnectedAt   pgtype.Timestamptz
	createdAt        time.Time
	updatedAt        time.Time
}

func (r *connectionRow) dests() []any {
	return []any{
		&r.id, &r.userID, &r.provider, &r.externalItemID, &r.institutionName,
		&r.ownerType, &r.ownerUserID, &r.ownerHouseholdID, &r.status,
		&r.lastSyncedAt, &r.disconnectedAt, &r.createdAt, &r.updatedAt,
	}
}

func (r *connectionRow) connection() Connection {
	return Connection{
		ID:               r.id,
		UserID:           r.userID,
		Provider:         r.provider,
		ExternalItemID:   r.externalItemID,
		InstitutionName:  stringPtr(r.institutionName),
		OwnerType:        r.ownerType,
		OwnerUserID:      stringPtr(r.ownerUserID),
		OwnerHouseholdID: stringPtr(r.ownerHouseholdID),
		Status:           r.status,
		LastSyncedAt:     timePtr(r.lastSyncedAt),
		DisconnectedAt:   timePtr(r.disconnectedAt),
		CreatedAt:        r.createdAt,
		UpdatedAt:        r.updatedAt,
	}
}

// ListConnections returns the connections created by userID, newest first.
func (s *Store) ListConnections(ctx context.Context, userID string, limit, offset int) ([]Connection, int64, error) {
	query := `SELECT ` + connectionColumns + `, count(*) OVER()
		FROM connections
		WHERE user_id = $1
		ORDER BY created_at DESC, id DESC
		LIMIT $2 OFFSET $3`

	rows, err := s.pool.Query(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list connections: %w", err)
	}
	defer rows.Close()

	conns := make([]Connection, 0, limit)
	var total int64
	for rows.Next() {
		var row connectionRow
		var count int64
		if err := rows.Scan(append(row.dests(), &count)...); err != nil {
			return nil, 0, fmt.Errorf("scan connection: %w", err)
		}
		conns = append(conns, row.connection())
		total = count
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list connections: %w", err)
	}
	return conns, total, nil
}

// GetConnection returns a connection by id if it belongs to userID.
func (s *Store) GetConnection(ctx context.Context, userID, id string) (Connection, error) {
	query := `SELECT ` + connectionColumns + `
		FROM connections
		WHERE id = $1 AND user_id = $2`

	var row connectionRow
	err := s.pool.QueryRow(ctx, query, id, userID).Scan(row.dests()...)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Connection{}, ErrConnectionNotFound
		}
		return Connection{}, fmt.Errorf("get connection: %w", err)
	}
	return row.connection(), nil
}

// GetConnectionByExternalItemID looks up a connection by provider item id (used by webhooks).
func (s *Store) GetConnectionByExternalItemID(ctx context.Context, provider, externalItemID string) (Connection, error) {
	query := `SELECT ` + connectionColumns + `
		FROM connections
		WHERE provider = $1 AND external_item_id = $2`

	var row connectionRow
	err := s.pool.QueryRow(ctx, query, provider, externalItemID).Scan(row.dests()...)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Connection{}, ErrConnectionNotFound
		}
		return Connection{}, fmt.Errorf("get connection by external item id: %w", err)
	}
	return row.connection(), nil
}

// CreateConnection inserts a new open-finance connection.
func (s *Store) CreateConnection(ctx context.Context, f ConnectionCreateFields) (Connection, error) {
	ownerType, ownerUserID, ownerHouseholdID := f.Scope.OwnerColumns()
	query := `INSERT INTO connections (
			user_id, provider, external_item_id, institution_name,
			owner_type, owner_user_id, owner_household_id, status
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING ` + connectionColumns

	var row connectionRow
	err := s.pool.QueryRow(ctx, query,
		f.UserID, f.Provider, f.ExternalItemID, f.InstitutionName,
		ownerType, ownerUserID, ownerHouseholdID, ConnectionStatusSyncing,
	).Scan(row.dests()...)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return Connection{}, ErrConnectionExists
		}
		return Connection{}, fmt.Errorf("create connection: %w", err)
	}
	return row.connection(), nil
}

// UpdateConnectionSync updates a connection's status, optional institution name, and last_synced_at.
func (s *Store) UpdateConnectionSync(ctx context.Context, id, status string, institutionName *string, syncedAt *time.Time) (Connection, error) {
	query := `UPDATE connections
		SET status = $2,
		    institution_name = COALESCE($3, institution_name),
		    last_synced_at = COALESCE($4, last_synced_at),
		    updated_at = now()
		WHERE id = $1
		RETURNING ` + connectionColumns

	var row connectionRow
	err := s.pool.QueryRow(ctx, query, id, status, institutionName, syncedAt).Scan(row.dests()...)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Connection{}, ErrConnectionNotFound
		}
		return Connection{}, fmt.Errorf("update connection sync: %w", err)
	}
	return row.connection(), nil
}

// DisconnectConnection marks a connection disconnected while preserving imported data.
func (s *Store) DisconnectConnection(ctx context.Context, userID, id string) (Connection, error) {
	query := `UPDATE connections
		SET status = $3,
		    disconnected_at = COALESCE(disconnected_at, now()),
		    updated_at = now()
		WHERE id = $1 AND user_id = $2
		RETURNING ` + connectionColumns

	var row connectionRow
	err := s.pool.QueryRow(ctx, query, id, userID, ConnectionStatusDisconnected).Scan(row.dests()...)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Connection{}, ErrConnectionNotFound
		}
		return Connection{}, fmt.Errorf("disconnect connection: %w", err)
	}
	return row.connection(), nil
}
