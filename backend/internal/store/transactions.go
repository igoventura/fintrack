package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// ErrTransactionNotFound is returned when a transaction does not exist, is soft
// deleted, or belongs to another user. Callers map it to 404 so ownership
// cannot be probed.
var ErrTransactionNotFound = errors.New("transaction not found")

// ErrTransferNotFound is returned when a transfer does not exist or its legs
// are not both accessible to the caller.
var ErrTransferNotFound = errors.New("transfer not found")

// Installment is the read-only credit-card metadata block (docs/assets/api.md).
type Installment struct {
	Number      int     `json:"number"`
	Total       int     `json:"total"`
	TotalAmount *int64  `json:"totalAmount"`
	GroupID     *string `json:"groupId"`
	BillID      *string `json:"billId"`
}

// Transaction is a transaction row in the API shape (docs/assets/api.md).
type Transaction struct {
	ID          string       `json:"id"`
	AccountID   string       `json:"accountId"`
	Amount      int64        `json:"amount"`
	Currency    string       `json:"currency"`
	Date        string       `json:"date"`
	Description *string      `json:"description"`
	CategoryID  *string      `json:"categoryId"`
	Type        string       `json:"type"`
	Status      string       `json:"status"`
	Source      string       `json:"source"`
	ExternalID  *string      `json:"externalId"`
	PostedAt    *time.Time   `json:"postedAt"`
	CreatedBy   *string      `json:"createdBy"`
	Installment *Installment `json:"installment"`
	Note        *string      `json:"note"`
	Tags        []string     `json:"tags"`
	// TransferID is set when this row is one leg of a transfer, so the UI can
	// delete the pair through /transfers without listing transfers separately.
	TransferID *string `json:"transferId"`
}

// TransactionFields are the writable columns shared by create and update.
type TransactionFields struct {
	AccountID   string
	Amount      int64
	Currency    string
	Date        string
	Description *string
	CategoryID  *string
	Type        string
	Status      string
	Note        *string
	Tags        []string
}

// TransactionQuery filters the transaction list. Scheduled rows are excluded
// unless a status is requested or IncludeScheduled is set.
type TransactionQuery struct {
	AccountID        string
	AccountIDs       []string
	From             string
	To               string
	CategoryID       string
	CategoryIDs      []string
	Tags             []string
	Type             string
	Status           string
	Search           string
	IncludeScheduled bool
	Limit            int
	Offset           int
}

// Transfer is a transfer row in the API shape (docs/assets/api.md).
type Transfer struct {
	ID                string  `json:"id"`
	FromTransactionID string  `json:"fromTransactionId"`
	ToTransactionID   string  `json:"toTransactionId"`
	Amount            int64   `json:"amount"`
	Currency          string  `json:"currency"`
	Date              string  `json:"date"`
	Description       *string `json:"description"`
}

// TransferFields are the writable columns for a new transfer.
type TransferFields struct {
	FromAccountID string
	ToAccountID   string
	Amount        int64
	Currency      string
	Date          string
	Description   *string
}

const transactionColumns = `t.id, t.account_id, t.amount, t.currency, t.date, t.description,
	t.category_id, t.type, t.status, t.source, t.external_id, t.posted_at, t.created_by,
	t.installment_number, t.installment_total, t.installment_total_amount,
	t.installment_group_id, t.external_bill_id, t.note, t.tags,
	(SELECT tr.id FROM transfers tr
		WHERE tr.source_transaction_id = t.id OR tr.target_transaction_id = t.id) AS transfer_id`

type transactionRow struct {
	id                     string
	accountID              string
	amount                 int64
	currency               string
	date                   pgtype.Date
	description            sql.NullString
	categoryID             sql.NullString
	typ                    string
	status                 string
	source                 string
	externalID             sql.NullString
	postedAt               pgtype.Timestamptz
	createdBy              sql.NullString
	installmentNumber      sql.NullInt32
	installmentTotal       sql.NullInt32
	installmentTotalAmount sql.NullInt64
	installmentGroupID     sql.NullString
	externalBillID         sql.NullString
	note                   sql.NullString
	tags                   []string
	transferID             sql.NullString
}

func (r *transactionRow) dests() []any {
	return []any{
		&r.id, &r.accountID, &r.amount, &r.currency, &r.date, &r.description,
		&r.categoryID, &r.typ, &r.status, &r.source, &r.externalID, &r.postedAt,
		&r.createdBy, &r.installmentNumber, &r.installmentTotal,
		&r.installmentTotalAmount, &r.installmentGroupID, &r.externalBillID,
		&r.note, &r.tags, &r.transferID,
	}
}

func (r *transactionRow) transaction() Transaction {
	t := Transaction{
		ID:          r.id,
		AccountID:   r.accountID,
		Amount:      r.amount,
		Currency:    strings.TrimSpace(r.currency),
		Date:        r.date.Time.Format("2006-01-02"),
		Description: stringPtr(r.description),
		CategoryID:  stringPtr(r.categoryID),
		Type:        r.typ,
		Status:      r.status,
		Source:      r.source,
		ExternalID:  stringPtr(r.externalID),
		PostedAt:    timePtr(r.postedAt),
		CreatedBy:   stringPtr(r.createdBy),
		Note:        stringPtr(r.note),
		Tags:        r.tags,
		TransferID:  stringPtr(r.transferID),
	}
	if t.Tags == nil {
		t.Tags = []string{}
	}
	if r.installmentNumber.Valid && r.installmentTotal.Valid {
		t.Installment = &Installment{
			Number:      int(r.installmentNumber.Int32),
			Total:       int(r.installmentTotal.Int32),
			TotalAmount: int64Ptr(r.installmentTotalAmount),
			GroupID:     stringPtr(r.installmentGroupID),
			BillID:      stringPtr(r.externalBillID),
		}
	}
	return t
}

// ListTransactions returns one page of transactions in scope plus the total
// count. Filters are combined with AND; scheduled rows are excluded unless the
// caller asked for a status or set IncludeScheduled.
func (s *Store) ListTransactions(ctx context.Context, scope OwnerScope, q TransactionQuery) ([]Transaction, int64, error) {
	args := []any{scope.OwnerID}
	ownerWhere := []string{"a.owner_type = 'user'", "a.owner_user_id = $1"}
	if scope.OwnerType == OwnerTypeHousehold {
		ownerWhere = []string{"a.owner_type = 'household'", "a.owner_household_id = $1"}
	}
	where := append(ownerWhere,
		"a.deleted_at IS NULL",
		"t.deleted_at IS NULL",
		"NOT EXISTS (SELECT 1 FROM reconciliation_matches rm WHERE rm.synced_transaction_id = t.id AND rm.status = 'matched')",
	)

	if q.AccountID != "" {
		args = append(args, q.AccountID)
		where = append(where, fmt.Sprintf("t.account_id = $%d", len(args)))
	}
	if len(q.AccountIDs) > 0 {
		args = append(args, q.AccountIDs)
		where = append(where, fmt.Sprintf("t.account_id = ANY($%d::uuid[])", len(args)))
	}
	if q.From != "" {
		args = append(args, q.From)
		where = append(where, fmt.Sprintf("t.date >= $%d::date", len(args)))
	}
	if q.To != "" {
		args = append(args, q.To)
		where = append(where, fmt.Sprintf("t.date <= $%d::date", len(args)))
	}
	if q.CategoryID != "" {
		args = append(args, q.CategoryID)
		where = append(where, fmt.Sprintf("t.category_id = $%d", len(args)))
	}
	if len(q.CategoryIDs) > 0 {
		args = append(args, q.CategoryIDs)
		where = append(where, fmt.Sprintf("t.category_id = ANY($%d::uuid[])", len(args)))
	}
	if len(q.Tags) > 0 {
		args = append(args, q.Tags)
		where = append(where, fmt.Sprintf("t.tags && $%d::text[]", len(args)))
	}
	if q.Type != "" {
		args = append(args, q.Type)
		where = append(where, fmt.Sprintf("t.type = $%d", len(args)))
	}
	if q.Status != "" {
		args = append(args, q.Status)
		where = append(where, fmt.Sprintf("t.status = $%d", len(args)))
	} else if !q.IncludeScheduled {
		where = append(where, "t.status <> 'scheduled'")
	}
	if q.Search != "" {
		args = append(args, "%"+q.Search+"%")
		where = append(where, fmt.Sprintf(
			"(t.description ILIKE $%d OR t.note ILIKE $%d)", len(args), len(args)))
	}

	args = append(args, q.Limit, q.Offset)
	query := `SELECT ` + transactionColumns + `, count(*) OVER()
		FROM transactions t
		JOIN accounts a ON a.id = t.account_id
		WHERE ` + strings.Join(where, " AND ") + `
		ORDER BY t.date DESC, t.created_at DESC, t.id DESC
		LIMIT $` + fmt.Sprint(len(args)-1) + ` OFFSET $` + fmt.Sprint(len(args))

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list transactions: %w", err)
	}
	defer rows.Close()

	list := make([]Transaction, 0, q.Limit)
	var total int64
	for rows.Next() {
		var row transactionRow
		var count int64
		if err := rows.Scan(append(row.dests(), &count)...); err != nil {
			return nil, 0, fmt.Errorf("scan transaction: %w", err)
		}
		list = append(list, row.transaction())
		total = count
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list transactions: %w", err)
	}

	return list, total, nil
}

// ListTransactionTags returns the distinct sorted tags used on active
// transactions within the given owner scope.
func (s *Store) ListTransactionTags(ctx context.Context, scope OwnerScope) ([]string, error) {
	ownerWhere := "a.owner_type = 'user' AND a.owner_user_id = $1"
	if scope.OwnerType == OwnerTypeHousehold {
		ownerWhere = "a.owner_type = 'household' AND a.owner_household_id = $1"
	}

	query := `SELECT DISTINCT tag
		FROM transactions t
		JOIN accounts a ON a.id = t.account_id
		CROSS JOIN LATERAL unnest(t.tags) AS tag
		WHERE ` + ownerWhere + `
		  AND a.deleted_at IS NULL
		  AND t.deleted_at IS NULL
		  AND NOT EXISTS (SELECT 1 FROM reconciliation_matches rm WHERE rm.synced_transaction_id = t.id AND rm.status = 'matched')
		ORDER BY tag ASC`

	rows, err := s.pool.Query(ctx, query, scope.OwnerID)
	if err != nil {
		return nil, fmt.Errorf("list transaction tags: %w", err)
	}
	defer rows.Close()

	tags := make([]string, 0)
	for rows.Next() {
		var tag string
		if err := rows.Scan(&tag); err != nil {
			return nil, fmt.Errorf("scan transaction tag: %w", err)
		}
		tags = append(tags, tag)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list transaction tags: %w", err)
	}
	return tags, nil
}

// GetTransaction returns an active transaction by id along with its account's
// owner scope. Callers must authorize access against the returned OwnerScope.
func (s *Store) GetTransaction(ctx context.Context, id string) (Transaction, OwnerScope, error) {
	query := `SELECT ` + transactionColumns + `, a.owner_type, a.owner_user_id, a.owner_household_id
		FROM transactions t
		JOIN accounts a ON a.id = t.account_id
		WHERE t.id = $1 AND t.deleted_at IS NULL AND a.deleted_at IS NULL`

	var (
		row              transactionRow
		ownerType        string
		ownerUserID      sql.NullString
		ownerHouseholdID sql.NullString
	)
	dests := append(row.dests(), &ownerType, &ownerUserID, &ownerHouseholdID)
	err := s.pool.QueryRow(ctx, query, id).Scan(dests...)
	if errors.Is(err, pgx.ErrNoRows) {
		return Transaction{}, OwnerScope{}, ErrTransactionNotFound
	}
	if err != nil {
		return Transaction{}, OwnerScope{}, fmt.Errorf("get transaction: %w", err)
	}
	scope := ScopeFromColumns(ownerType, stringPtr(ownerUserID), stringPtr(ownerHouseholdID))
	return row.transaction(), scope, nil
}

// CreateTransaction inserts a manual transaction and returns its API shape.
func (s *Store) CreateTransaction(ctx context.Context, userID string, f TransactionFields) (Transaction, error) {
	const query = `INSERT INTO transactions
		(account_id, amount, currency, date, description, category_id, type, status,
		 source, created_by, posted_at, note, tags)
		VALUES ($1, $2, $3, $4::date, $5, $6, $7, $8, 'manual', $9,
			CASE WHEN $8::text = 'posted' THEN now() ELSE NULL END, $10, $11)
		RETURNING id`

	var id string
	err := s.pool.QueryRow(ctx, query,
		f.AccountID, f.Amount, f.Currency, f.Date, f.Description, f.CategoryID,
		f.Type, f.Status, userID, f.Note, tagsArg(f.Tags),
	).Scan(&id)
	if err != nil {
		return Transaction{}, fmt.Errorf("create transaction: %w", err)
	}
	tx, _, err := s.GetTransaction(ctx, id)
	return tx, err
}

// UpdateTransaction replaces the writable columns of a transaction. Callers
// must verify authorization on both the existing and destination accounts.
func (s *Store) UpdateTransaction(ctx context.Context, id string, f TransactionFields) (Transaction, error) {
	const query = `UPDATE transactions SET
			account_id   = $2,
			amount       = $3,
			currency     = $4,
			date         = $5::date,
			description  = $6,
			category_id  = $7,
			type         = $8,
			status       = $9,
			note         = $10,
			tags         = $11,
			posted_at    = CASE WHEN $9::text = 'posted' THEN COALESCE(posted_at, now()) ELSE NULL END,
			updated_at   = now()
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING id`

	var updatedID string
	err := s.pool.QueryRow(ctx, query,
		id, f.AccountID, f.Amount, f.Currency, f.Date, f.Description,
		f.CategoryID, f.Type, f.Status, f.Note, tagsArg(f.Tags),
	).Scan(&updatedID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Transaction{}, ErrTransactionNotFound
	}
	if err != nil {
		return Transaction{}, fmt.Errorf("update transaction: %w", err)
	}
	tx, _, err := s.GetTransaction(ctx, updatedID)
	return tx, err
}

// DeleteTransaction soft deletes a transaction. When the row is one leg of a
// transfer, both legs and the transfer row are removed so the invariant holds.
func (s *Store) DeleteTransaction(ctx context.Context, id string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin delete transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var transferID sql.NullString
	err = tx.QueryRow(ctx, `SELECT
			(SELECT tr.id FROM transfers tr
				WHERE tr.source_transaction_id = t.id OR tr.target_transaction_id = t.id)
		FROM transactions t
		JOIN accounts a ON a.id = t.account_id
		WHERE t.id = $1 AND t.deleted_at IS NULL AND a.deleted_at IS NULL
		FOR UPDATE OF t`, id).Scan(&transferID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrTransactionNotFound
	}
	if err != nil {
		return fmt.Errorf("load transaction: %w", err)
	}

	if transferID.Valid {
		if err := deleteTransferPair(ctx, tx, transferID.String); err != nil {
			return err
		}
	} else {
		if _, err := tx.Exec(ctx, `DELETE FROM reconciliation_matches
			WHERE manual_transaction_id = $1 OR synced_transaction_id = $1`, id); err != nil {
			return fmt.Errorf("delete reconciliation matches: %w", err)
		}
		if _, err := tx.Exec(ctx, `UPDATE transactions
			SET deleted_at = now(), updated_at = now()
			WHERE id = $1 AND deleted_at IS NULL`, id); err != nil {
			return fmt.Errorf("delete transaction: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit delete transaction: %w", err)
	}
	return nil
}

// CreateTransfer writes both transfer legs and the transfer row atomically.
func (s *Store) CreateTransfer(ctx context.Context, userID string, f TransferFields) (Transfer, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Transfer{}, fmt.Errorf("begin create transfer: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	outID, err := insertTransferLeg(ctx, tx, userID, f.FromAccountID, -f.Amount,
		f.Currency, f.Date, f.Description)
	if err != nil {
		return Transfer{}, err
	}
	inID, err := insertTransferLeg(ctx, tx, userID, f.ToAccountID, f.Amount,
		f.Currency, f.Date, f.Description)
	if err != nil {
		return Transfer{}, err
	}

	var transferID string
	err = tx.QueryRow(ctx, `INSERT INTO transfers (source_transaction_id, target_transaction_id)
		VALUES ($1, $2) RETURNING id`, outID, inID).Scan(&transferID)
	if err != nil {
		return Transfer{}, fmt.Errorf("create transfer: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return Transfer{}, fmt.Errorf("commit create transfer: %w", err)
	}

	return Transfer{
		ID:                transferID,
		FromTransactionID: outID,
		ToTransactionID:   inID,
		Amount:            f.Amount,
		Currency:          f.Currency,
		Date:              f.Date,
		Description:       f.Description,
	}, nil
}

// GetTransferOwners returns the owner scopes of both accounts linked by a
// transfer so callers can authorize deletion.
func (s *Store) GetTransferOwners(ctx context.Context, id string) ([]OwnerScope, error) {
	var (
		saType, taType      string
		saUser, saHousehold sql.NullString
		taUser, taHousehold sql.NullString
	)
	err := s.pool.QueryRow(ctx, `SELECT
			sa.owner_type, sa.owner_user_id, sa.owner_household_id,
			ta.owner_type, ta.owner_user_id, ta.owner_household_id
		FROM transfers tr
		JOIN transactions st ON st.id = tr.source_transaction_id AND st.deleted_at IS NULL
		JOIN accounts sa ON sa.id = st.account_id AND sa.deleted_at IS NULL
		JOIN transactions tt ON tt.id = tr.target_transaction_id AND tt.deleted_at IS NULL
		JOIN accounts ta ON ta.id = tt.account_id AND ta.deleted_at IS NULL
		WHERE tr.id = $1`, id).Scan(
		&saType, &saUser, &saHousehold,
		&taType, &taUser, &taHousehold,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrTransferNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("load transfer owners: %w", err)
	}
	return []OwnerScope{
		ScopeFromColumns(saType, stringPtr(saUser), stringPtr(saHousehold)),
		ScopeFromColumns(taType, stringPtr(taUser), stringPtr(taHousehold)),
	}, nil
}

// DeleteTransfer removes both legs and the transfer row atomically.
func (s *Store) DeleteTransfer(ctx context.Context, id string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin delete transfer: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var transferID string
	err = tx.QueryRow(ctx, `SELECT tr.id
		FROM transfers tr
		WHERE tr.id = $1
		FOR UPDATE OF tr`, id).Scan(&transferID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrTransferNotFound
	}
	if err != nil {
		return fmt.Errorf("load transfer: %w", err)
	}

	if err := deleteTransferPair(ctx, tx, transferID); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit delete transfer: %w", err)
	}
	return nil
}

func insertTransferLeg(
	ctx context.Context, tx pgx.Tx, userID, accountID string,
	amount int64, currency, date string, description *string,
) (string, error) {
	const query = `INSERT INTO transactions
		(account_id, amount, currency, date, description, type, status, source,
		 created_by, posted_at)
		VALUES ($1, $2, $3, $4::date, $5, 'transfer', 'posted', 'manual', $6, now())
		RETURNING id`

	var id string
	err := tx.QueryRow(ctx, query,
		accountID, amount, currency, date, description, userID,
	).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("create transfer leg: %w", err)
	}
	return id, nil
}

func deleteTransferPair(ctx context.Context, tx pgx.Tx, transferID string) error {
	if _, err := tx.Exec(ctx, `UPDATE transactions
		SET deleted_at = now(), updated_at = now()
		WHERE deleted_at IS NULL AND id IN (
			SELECT source_transaction_id FROM transfers WHERE id = $1
			UNION
			SELECT target_transaction_id FROM transfers WHERE id = $1)`,
		transferID); err != nil {
		return fmt.Errorf("delete transfer legs: %w", err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM transfers WHERE id = $1`, transferID); err != nil {
		return fmt.Errorf("delete transfer: %w", err)
	}
	return nil
}

// SyncedTransactionFields are the fields upserted during open-finance sync.
type SyncedTransactionFields struct {
	AccountID   string
	ExternalID  string
	Amount      int64
	Currency    string
	Date        string
	Description *string
	Type        string
	Status      string
	PostedAt    *time.Time
	Installment *Installment
}

// UpsertSyncedTransaction inserts or updates a synced transaction idempotently
// using the natural key (account_id, external_id) where source='synced'.
func (s *Store) UpsertSyncedTransaction(ctx context.Context, f SyncedTransactionFields) (Transaction, error) {
	var instNum, instTotal *int
	var instTotalAmt *int64
	var instGroupID, billID *string
	if f.Installment != nil {
		n := f.Installment.Number
		t := f.Installment.Total
		instNum = &n
		instTotal = &t
		instTotalAmt = f.Installment.TotalAmount
		instGroupID = f.Installment.GroupID
		billID = f.Installment.BillID
	}

	query := `INSERT INTO transactions AS t (
			account_id, amount, currency, date, description,
			type, status, source, external_id, posted_at,
			installment_number, installment_total, installment_total_amount,
			installment_group_id, external_bill_id
		)
		VALUES (
			$1, $2, $3, $4::date, $5,
			$6, $7, 'synced', $8, $9,
			$10, $11, $12,
			$13, $14
		)
		ON CONFLICT (account_id, external_id) WHERE source = 'synced' AND external_id IS NOT NULL AND deleted_at IS NULL
		DO UPDATE SET
			amount = EXCLUDED.amount,
			currency = EXCLUDED.currency,
			date = EXCLUDED.date,
			description = EXCLUDED.description,
			type = EXCLUDED.type,
			status = EXCLUDED.status,
			posted_at = COALESCE(EXCLUDED.posted_at, t.posted_at),
			installment_number = EXCLUDED.installment_number,
			installment_total = EXCLUDED.installment_total,
			installment_total_amount = EXCLUDED.installment_total_amount,
			installment_group_id = EXCLUDED.installment_group_id,
			external_bill_id = EXCLUDED.external_bill_id,
			updated_at = now()
		RETURNING ` + transactionColumns

	var row transactionRow
	err := s.pool.QueryRow(ctx, query,
		f.AccountID, f.Amount, f.Currency, f.Date, f.Description,
		f.Type, f.Status, f.ExternalID, f.PostedAt,
		instNum, instTotal, instTotalAmt,
		instGroupID, billID,
	).Scan(row.dests()...)
	if err != nil {
		return Transaction{}, fmt.Errorf("upsert synced transaction: %w", err)
	}
	return row.transaction(), nil
}

func tagsArg(tags []string) []string {
	if tags == nil {
		return []string{}
	}
	return tags
}

func timePtr(v pgtype.Timestamptz) *time.Time {
	if !v.Valid {
		return nil
	}
	t := v.Time.UTC()
	return &t
}
