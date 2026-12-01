package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// ErrAccountNotFound is returned when an account does not exist, is soft
// deleted, or belongs to another user. Callers map it to 404 so ownership
// cannot be probed.
var ErrAccountNotFound = errors.New("account not found")

// CreditCard is the read-only creditData block synced from the provider.
// Manual cards only carry Account.CreditLimit, so this stays nil until Part 05.
type CreditCard struct {
	Brand          *string `json:"brand"`
	Level          *string `json:"level"`
	Limit          *int64  `json:"limit"`
	AvailableLimit *int64  `json:"availableLimit"`
	DueDate        *string `json:"dueDate"`
	CloseDate      *string `json:"closeDate"`
	MinimumPayment *int64  `json:"minimumPayment"`
}

// Account is an account row in the API shape (docs/assets/api.md).
type Account struct {
	ID            string      `json:"id"`
	Name          string      `json:"name"`
	Type          string      `json:"type"`
	Currency      string      `json:"currency"`
	Institution   *string     `json:"institution"`
	AccountNumber *string     `json:"accountNumber"`
	CreditLimit   *int64      `json:"creditLimit"`
	CreditCard    *CreditCard `json:"creditCard"`
	// StatementCloseDay is the credit-card statement closing day (1-31).
	StatementCloseDay *int    `json:"statementCloseDay"`
	Balance           int64   `json:"balance"`
	OwnerType         string  `json:"ownerType"`
	OwnerUserID       *string `json:"ownerUserId"`
	OwnerHouseholdID  *string `json:"ownerHouseholdId"`
	Source            string  `json:"source"`
	ExternalAccountID *string `json:"externalAccountId"`
	// ConnectionID links synced accounts to their open-finance connection.
	ConnectionID *string   `json:"connectionId"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"-"`
	UpdatedAt    time.Time `json:"-"`
}

// AccountFields are the user-editable columns shared by create and update.
type AccountFields struct {
	Name          string
	Type          string
	Currency      string
	Institution   *string
	AccountNumber *string
	CreditLimit   *int64
	Balance       int64
	// StatementCloseDay is only kept for credit_card accounts.
	StatementCloseDay *int
}

// SyncedAccountFields are the fields upserted during open-finance sync.
type SyncedAccountFields struct {
	ExternalAccountID string
	ConnectionID      string
	Name              string
	Type              string
	Currency          string
	Institution       *string
	AccountNumber     *string
	Balance           int64
	CreditCard        *CreditCard
}

const accountColumns = `id, name, type, currency, institution, account_number,
	credit_limit, credit_brand, credit_level, available_credit_limit,
	balance_due_date, balance_close_date, minimum_payment, balance,
	owner_type, owner_user_id, owner_household_id, source,
	external_account_id, connection_id, status, created_at, updated_at,
	statement_close_day`

type accountRow struct {
	id                string
	name              string
	typ               string
	currency          string
	institution       sql.NullString
	accountNumber     sql.NullString
	creditLimit       sql.NullInt64
	creditBrand       sql.NullString
	creditLevel       sql.NullString
	availableLimit    sql.NullInt64
	balanceDueDate    pgtype.Date
	balanceCloseDate  pgtype.Date
	minimumPayment    sql.NullInt64
	balance           int64
	ownerType         string
	ownerUserID       sql.NullString
	ownerHouseholdID  sql.NullString
	source            string
	externalAccountID sql.NullString
	connectionID      sql.NullString
	status            string
	createdAt         time.Time
	updatedAt         time.Time
	statementCloseDay sql.NullInt16
}

func (r *accountRow) dests() []any {
	return []any{
		&r.id, &r.name, &r.typ, &r.currency, &r.institution, &r.accountNumber,
		&r.creditLimit, &r.creditBrand, &r.creditLevel, &r.availableLimit,
		&r.balanceDueDate, &r.balanceCloseDate, &r.minimumPayment, &r.balance,
		&r.ownerType, &r.ownerUserID, &r.ownerHouseholdID, &r.source,
		&r.externalAccountID, &r.connectionID, &r.status, &r.createdAt, &r.updatedAt,
		&r.statementCloseDay,
	}
}

func (r *accountRow) account() Account {
	account := Account{
		ID:                r.id,
		Name:              r.name,
		Type:              r.typ,
		Currency:          r.currency,
		Institution:       stringPtr(r.institution),
		AccountNumber:     stringPtr(r.accountNumber),
		CreditLimit:       int64Ptr(r.creditLimit),
		Balance:           r.balance,
		OwnerType:         r.ownerType,
		OwnerUserID:       stringPtr(r.ownerUserID),
		OwnerHouseholdID:  stringPtr(r.ownerHouseholdID),
		Source:            r.source,
		ExternalAccountID: stringPtr(r.externalAccountID),
		ConnectionID:      stringPtr(r.connectionID),
		Status:            r.status,
		StatementCloseDay: int16Ptr(r.statementCloseDay),
		CreatedAt:         r.createdAt,
		UpdatedAt:         r.updatedAt,
	}

	if r.typ == "credit_card" {
		brand := stringPtr(r.creditBrand)
		level := stringPtr(r.creditLevel)
		limit := int64Ptr(r.creditLimit)
		available := int64Ptr(r.availableLimit)
		due := datePtr(r.balanceDueDate)
		closeDate := datePtr(r.balanceCloseDate)
		minimum := int64Ptr(r.minimumPayment)
		if brand != nil || level != nil || available != nil || due != nil ||
			closeDate != nil || minimum != nil {
			account.CreditCard = &CreditCard{
				Brand:          brand,
				Level:          level,
				Limit:          limit,
				AvailableLimit: available,
				DueDate:        due,
				CloseDate:      closeDate,
				MinimumPayment: minimum,
			}
		}
	}

	return account
}

// OwnerScope returns the account's user or household owner scope.
func (a Account) OwnerScope() OwnerScope {
	return ScopeFromColumns(a.OwnerType, a.OwnerUserID, a.OwnerHouseholdID)
}

// ListAccounts returns accounts in the given owner scope, newest first, plus
// the total count for pagination.
func (s *Store) ListAccounts(ctx context.Context, scope OwnerScope, limit, offset int) ([]Account, int64, error) {
	ownerClause := "owner_type = 'user' AND owner_user_id = $1"
	if scope.OwnerType == OwnerTypeHousehold {
		ownerClause = "owner_type = 'household' AND owner_household_id = $1"
	}

	query := `SELECT ` + accountColumns + `, count(*) OVER()
		FROM accounts
		WHERE ` + ownerClause + ` AND deleted_at IS NULL
		ORDER BY created_at DESC, id DESC
		LIMIT $2 OFFSET $3`

	rows, err := s.pool.Query(ctx, query, scope.OwnerID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list accounts: %w", err)
	}
	defer rows.Close()

	accounts := make([]Account, 0, limit)
	var total int64
	for rows.Next() {
		var row accountRow
		var count int64
		if err := rows.Scan(append(row.dests(), &count)...); err != nil {
			return nil, 0, fmt.Errorf("scan account: %w", err)
		}
		accounts = append(accounts, row.account())
		total = count
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list accounts: %w", err)
	}

	return accounts, total, nil
}

// GetAccount returns an active (non-deleted) account by id. Callers must check
// authorization against the returned account's OwnerScope.
func (s *Store) GetAccount(ctx context.Context, id string) (Account, error) {
	query := `SELECT ` + accountColumns + `
		FROM accounts
		WHERE id = $1 AND deleted_at IS NULL`

	var row accountRow
	err := s.pool.QueryRow(ctx, query, id).Scan(row.dests()...)
	if errors.Is(err, pgx.ErrNoRows) {
		return Account{}, ErrAccountNotFound
	}
	if err != nil {
		return Account{}, fmt.Errorf("get account: %w", err)
	}
	return row.account(), nil
}

// CreateAccount inserts a manual account owned by scope.
func (s *Store) CreateAccount(ctx context.Context, scope OwnerScope, f AccountFields) (Account, error) {
	ownerType, ownerUserID, ownerHouseholdID := scope.OwnerColumns()
	query := `INSERT INTO accounts
		(name, type, currency, institution, account_number, credit_limit, balance,
		 owner_type, owner_user_id, owner_household_id, source, status, statement_close_day)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, 'manual', 'active', $11)
		RETURNING ` + accountColumns

	var row accountRow
	err := s.pool.QueryRow(ctx, query,
		f.Name, f.Type, f.Currency, f.Institution, f.AccountNumber,
		creditLimitArg(f), f.Balance, ownerType, ownerUserID, ownerHouseholdID,
		statementCloseDayArg(f),
	).Scan(row.dests()...)
	if err != nil {
		return Account{}, fmt.Errorf("create account: %w", err)
	}
	return row.account(), nil
}

// UpdateAccount replaces the editable fields and owner of an account.
// Credit-data columns are read-only and cleared if the type changes away from
// credit_card.
func (s *Store) UpdateAccount(ctx context.Context, id string, scope OwnerScope, f AccountFields) (Account, error) {
	ownerType, ownerUserID, ownerHouseholdID := scope.OwnerColumns()
	query := `UPDATE accounts SET
			name               = $2,
			type               = $3,
			currency           = $4,
			institution        = $5,
			account_number     = $6,
			credit_limit       = CASE WHEN $3 = 'credit_card' THEN $7::bigint ELSE NULL END,
			credit_brand       = CASE WHEN $3 = 'credit_card' THEN credit_brand ELSE NULL END,
			credit_level       = CASE WHEN $3 = 'credit_card' THEN credit_level ELSE NULL END,
			available_credit_limit = CASE WHEN $3 = 'credit_card' THEN available_credit_limit ELSE NULL END,
			balance_due_date   = CASE WHEN $3 = 'credit_card' THEN balance_due_date ELSE NULL END,
			balance_close_date = CASE WHEN $3 = 'credit_card' THEN balance_close_date ELSE NULL END,
			minimum_payment    = CASE WHEN $3 = 'credit_card' THEN minimum_payment ELSE NULL END,
			statement_close_day = CASE WHEN $3 = 'credit_card' THEN $12::smallint ELSE NULL END,
			balance            = $8,
			owner_type         = $9,
			owner_user_id      = $10,
			owner_household_id = $11,
			updated_at         = now()
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING ` + accountColumns

	var row accountRow
	err := s.pool.QueryRow(ctx, query,
		id, f.Name, f.Type, f.Currency, f.Institution, f.AccountNumber,
		creditLimitArg(f), f.Balance, ownerType, ownerUserID, ownerHouseholdID,
		statementCloseDayArg(f),
	).Scan(row.dests()...)
	if errors.Is(err, pgx.ErrNoRows) {
		return Account{}, ErrAccountNotFound
	}
	if err != nil {
		return Account{}, fmt.Errorf("update account: %w", err)
	}
	return row.account(), nil
}

// DeleteAccount soft deletes an account and cascades to its transactions.
// When a cascaded transaction is one leg of a transfer, the other leg is soft
// deleted and the transfer row is removed so a dangling link cannot survive.
func (s *Store) DeleteAccount(ctx context.Context, id string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin delete account: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	const accountQuery = `UPDATE accounts
		SET deleted_at = now(), updated_at = now()
		WHERE id = $1 AND deleted_at IS NULL`

	tag, err := tx.Exec(ctx, accountQuery, id)
	if err != nil {
		return fmt.Errorf("delete account: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrAccountNotFound
	}

	// Soft delete both legs of every transfer touching this account.
	if _, err := tx.Exec(ctx, `UPDATE transactions
		SET deleted_at = now(), updated_at = now()
		WHERE deleted_at IS NULL AND id IN (
			SELECT tr.source_transaction_id FROM transfers tr
			JOIN transactions x ON x.id IN (tr.source_transaction_id, tr.target_transaction_id)
			WHERE x.account_id = $1
			UNION
			SELECT tr.target_transaction_id FROM transfers tr
			JOIN transactions x ON x.id IN (tr.source_transaction_id, tr.target_transaction_id)
			WHERE x.account_id = $1)`, id); err != nil {
		return fmt.Errorf("delete account transfers: %w", err)
	}

	if _, err := tx.Exec(ctx, `DELETE FROM transfers tr
		USING transactions x
		WHERE (tr.source_transaction_id = x.id OR tr.target_transaction_id = x.id)
		  AND x.account_id = $1`, id); err != nil {
		return fmt.Errorf("delete account transfer links: %w", err)
	}

	if _, err := tx.Exec(ctx, `UPDATE transactions
		SET deleted_at = now(), updated_at = now()
		WHERE account_id = $1 AND deleted_at IS NULL`, id); err != nil {
		return fmt.Errorf("delete account transactions: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit delete account: %w", err)
	}
	return nil
}

// UpsertSyncedAccount inserts or updates a synced account idempotently using
// the natural key (source='synced', external_account_id).
func (s *Store) UpsertSyncedAccount(ctx context.Context, scope OwnerScope, f SyncedAccountFields) (Account, error) {
	ownerType, ownerUserID, ownerHouseholdID := scope.OwnerColumns()

	var creditLimit, availableLimit, minimumPayment *int64
	var creditBrand, creditLevel, dueDate, closeDate *string
	if f.Type == "credit_card" && f.CreditCard != nil {
		creditLimit = f.CreditCard.Limit
		creditBrand = f.CreditCard.Brand
		creditLevel = f.CreditCard.Level
		availableLimit = f.CreditCard.AvailableLimit
		dueDate = f.CreditCard.DueDate
		closeDate = f.CreditCard.CloseDate
		minimumPayment = f.CreditCard.MinimumPayment
	}

	query := `INSERT INTO accounts (
			name, type, currency, institution, account_number,
			credit_limit, credit_brand, credit_level, available_credit_limit,
			balance_due_date, balance_close_date, minimum_payment, balance,
			owner_type, owner_user_id, owner_household_id,
			source, external_account_id, connection_id, status,
			statement_close_day
		)
		VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9,
			$10::date, $11::date, $12, $13,
			$14, $15, $16,
			'synced', $17, $18, 'active',
			CASE WHEN $2 = 'credit_card' THEN EXTRACT(DAY FROM $11::date)::smallint END
		)
		ON CONFLICT (source, external_account_id) WHERE external_account_id IS NOT NULL AND deleted_at IS NULL
		DO UPDATE SET
			name = EXCLUDED.name,
			type = EXCLUDED.type,
			currency = EXCLUDED.currency,
			institution = COALESCE(EXCLUDED.institution, accounts.institution),
			account_number = COALESCE(EXCLUDED.account_number, accounts.account_number),
			credit_limit = EXCLUDED.credit_limit,
			credit_brand = EXCLUDED.credit_brand,
			credit_level = EXCLUDED.credit_level,
			available_credit_limit = EXCLUDED.available_credit_limit,
			balance_due_date = EXCLUDED.balance_due_date,
			balance_close_date = EXCLUDED.balance_close_date,
			minimum_payment = EXCLUDED.minimum_payment,
			balance = EXCLUDED.balance,
			connection_id = EXCLUDED.connection_id,
			-- Keep a user-set closing day; only fill it when empty.
			statement_close_day = CASE WHEN EXCLUDED.type = 'credit_card'
				THEN COALESCE(accounts.statement_close_day, EXCLUDED.statement_close_day)
				ELSE NULL END,
			updated_at = now()
		RETURNING ` + accountColumns

	var row accountRow
	err := s.pool.QueryRow(ctx, query,
		f.Name, f.Type, f.Currency, f.Institution, f.AccountNumber,
		creditLimit, creditBrand, creditLevel, availableLimit,
		dueDate, closeDate, minimumPayment, f.Balance,
		ownerType, ownerUserID, ownerHouseholdID,
		f.ExternalAccountID, f.ConnectionID,
	).Scan(row.dests()...)
	if err != nil {
		return Account{}, fmt.Errorf("upsert synced account: %w", err)
	}
	return row.account(), nil
}

func creditLimitArg(f AccountFields) *int64 {
	if f.Type != "credit_card" {
		return nil
	}
	return f.CreditLimit
}

func statementCloseDayArg(f AccountFields) *int {
	if f.Type != "credit_card" {
		return nil
	}
	return f.StatementCloseDay
}

func int16Ptr(v sql.NullInt16) *int {
	if !v.Valid {
		return nil
	}
	n := int(v.Int16)
	return &n
}

func stringPtr(v sql.NullString) *string {
	if !v.Valid {
		return nil
	}
	s := v.String
	return &s
}

func int64Ptr(v sql.NullInt64) *int64 {
	if !v.Valid {
		return nil
	}
	n := v.Int64
	return &n
}

func datePtr(v pgtype.Date) *string {
	if !v.Valid {
		return nil
	}
	s := v.Time.Format("2006-01-02")
	return &s
}
