package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// Investment is a read-only investment position in the API shape (docs/assets/api.md).
type Investment struct {
	ID               string    `json:"id"`
	Type             string    `json:"type"`
	Subtype          *string   `json:"subtype"`
	Name             string    `json:"name"`
	Code             *string   `json:"code"`
	ISIN             *string   `json:"isin"`
	Issuer           *string   `json:"issuer"`
	Institution      *string   `json:"institution"`
	Quantity         *float64  `json:"quantity"`
	Amount           int64     `json:"amount"`
	Balance          int64     `json:"balance"`
	Currency         string    `json:"currency"`
	Status           string    `json:"status"`
	OwnerType        string    `json:"ownerType"`
	OwnerUserID      *string   `json:"ownerUserId"`
	OwnerHouseholdID *string   `json:"ownerHouseholdId"`
	Source           string    `json:"source"`
	ExternalID       *string   `json:"externalId"`
	ConnectionID     *string   `json:"connectionId"`
	CreatedAt        time.Time `json:"-"`
	UpdatedAt        time.Time `json:"-"`
}

// SyncedInvestmentFields are the fields upserted during open-finance sync.
type SyncedInvestmentFields struct {
	ExternalID   string
	ConnectionID string
	Type         string
	Subtype      *string
	Name         string
	Code         *string
	ISIN         *string
	Issuer       *string
	Institution  *string
	Quantity     *float64
	Amount       int64
	Balance      int64
	Currency     string
	Status       string
}

const investmentColumns = `id, owner_type, owner_user_id, owner_household_id,
	type, subtype, name, code, isin, issuer, institution,
	quantity::double precision, amount, balance, currency, status,
	source, external_id, connection_id, created_at, updated_at`

type investmentRow struct {
	id               string
	ownerType        string
	ownerUserID      sql.NullString
	ownerHouseholdID sql.NullString
	typ              string
	subtype          sql.NullString
	name             string
	code             sql.NullString
	isin             sql.NullString
	issuer           sql.NullString
	institution      sql.NullString
	quantity         sql.NullFloat64
	amount           int64
	balance          int64
	currency         string
	status           string
	source           string
	externalID       sql.NullString
	connectionID     sql.NullString
	createdAt        time.Time
	updatedAt        time.Time
}

func (r *investmentRow) dests() []any {
	return []any{
		&r.id, &r.ownerType, &r.ownerUserID, &r.ownerHouseholdID,
		&r.typ, &r.subtype, &r.name, &r.code, &r.isin, &r.issuer, &r.institution,
		&r.quantity, &r.amount, &r.balance, &r.currency, &r.status,
		&r.source, &r.externalID, &r.connectionID, &r.createdAt, &r.updatedAt,
	}
}

func (r *investmentRow) investment() Investment {
	return Investment{
		ID:               r.id,
		Type:             r.typ,
		Subtype:          stringPtr(r.subtype),
		Name:             r.name,
		Code:             stringPtr(r.code),
		ISIN:             stringPtr(r.isin),
		Issuer:           stringPtr(r.issuer),
		Institution:      stringPtr(r.institution),
		Quantity:         float64Ptr(r.quantity),
		Amount:           r.amount,
		Balance:          r.balance,
		Currency:         r.currency,
		Status:           r.status,
		OwnerType:        r.ownerType,
		OwnerUserID:      stringPtr(r.ownerUserID),
		OwnerHouseholdID: stringPtr(r.ownerHouseholdID),
		Source:           r.source,
		ExternalID:       stringPtr(r.externalID),
		ConnectionID:     stringPtr(r.connectionID),
		CreatedAt:        r.createdAt,
		UpdatedAt:        r.updatedAt,
	}
}

// ListInvestments returns investments in the given owner scope, ordered by balance desc then name.
func (s *Store) ListInvestments(ctx context.Context, scope OwnerScope, limit, offset int) ([]Investment, int64, error) {
	ownerClause := "owner_type = 'user' AND owner_user_id = $1"
	if scope.OwnerType == OwnerTypeHousehold {
		ownerClause = "owner_type = 'household' AND owner_household_id = $1"
	}

	query := `SELECT ` + investmentColumns + `, count(*) OVER()
		FROM investments
		WHERE ` + ownerClause + ` AND deleted_at IS NULL
		ORDER BY balance DESC, name ASC, id ASC
		LIMIT $2 OFFSET $3`

	rows, err := s.pool.Query(ctx, query, scope.OwnerID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list investments: %w", err)
	}
	defer rows.Close()

	investments := make([]Investment, 0, limit)
	var total int64
	for rows.Next() {
		var row investmentRow
		var count int64
		if err := rows.Scan(append(row.dests(), &count)...); err != nil {
			return nil, 0, fmt.Errorf("scan investment: %w", err)
		}
		investments = append(investments, row.investment())
		total = count
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list investments: %w", err)
	}
	return investments, total, nil
}

// UpsertSyncedInvestment inserts or updates a synced investment position idempotently
// using the natural key (source='synced', external_id).
func (s *Store) UpsertSyncedInvestment(ctx context.Context, scope OwnerScope, f SyncedInvestmentFields) (Investment, error) {
	ownerType, ownerUserID, ownerHouseholdID := scope.OwnerColumns()
	query := `INSERT INTO investments (
			owner_type, owner_user_id, owner_household_id,
			type, subtype, name, code, isin, issuer, institution,
			quantity, amount, balance, currency, status,
			source, external_id, connection_id
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, 'synced', $16, $17)
		ON CONFLICT (source, external_id) WHERE external_id IS NOT NULL AND deleted_at IS NULL
		DO UPDATE SET
			type = EXCLUDED.type,
			subtype = EXCLUDED.subtype,
			name = EXCLUDED.name,
			code = EXCLUDED.code,
			isin = EXCLUDED.isin,
			issuer = EXCLUDED.issuer,
			institution = EXCLUDED.institution,
			quantity = EXCLUDED.quantity,
			amount = EXCLUDED.amount,
			balance = EXCLUDED.balance,
			currency = EXCLUDED.currency,
			status = EXCLUDED.status,
			connection_id = EXCLUDED.connection_id,
			updated_at = now()
		RETURNING ` + investmentColumns

	var row investmentRow
	err := s.pool.QueryRow(ctx, query,
		ownerType, ownerUserID, ownerHouseholdID,
		f.Type, f.Subtype, f.Name, f.Code, f.ISIN, f.Issuer, f.Institution,
		f.Quantity, f.Amount, f.Balance, f.Currency, f.Status,
		f.ExternalID, f.ConnectionID,
	).Scan(row.dests()...)
	if err != nil {
		return Investment{}, fmt.Errorf("upsert synced investment: %w", err)
	}
	return row.investment(), nil
}

func float64Ptr(v sql.NullFloat64) *float64 {
	if !v.Valid {
		return nil
	}
	f := v.Float64
	return &f
}
