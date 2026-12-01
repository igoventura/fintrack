package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Reconciliation match statuses and methods (docs/assets/reconciliation.md).
const (
	ReconcileStatusMatched   = "matched"
	ReconcileStatusSuggested = "suggested"
	ReconcileStatusIgnored   = "ignored"

	ReconcileMethodExternalID  = "external_id"
	ReconcileMethodAmountDate  = "amount_date"
	ReconcileMethodDescription = "description"
	ReconcileMethodManual      = "manual"
)

// ErrReconcileMatchNotFound is returned when a reconciliation match or ignored
// row does not exist or is outside the caller's scope.
var ErrReconcileMatchNotFound = errors.New("reconciliation match not found")

// ErrReconcileConflict is returned when a transaction is already matched or
// ignored in a way that conflicts with the requested transition.
var ErrReconcileConflict = errors.New("reconciliation conflict")

// ReconciliationMatch is the API shape for a reconciliation match row with
// embedded manual and synced transactions (docs/assets/api.md).
type ReconciliationMatch struct {
	ID                  string       `json:"id"`
	ManualTransactionID *string      `json:"manualTransactionId"`
	SyncedTransactionID string       `json:"syncedTransactionId"`
	Confidence          float64      `json:"confidence"`
	Method              string       `json:"method"`
	Status              string       `json:"status"`
	Manual              *Transaction `json:"manual"`
	Synced              *Transaction `json:"synced"`
}

// SuggestionInput is one candidate suggestion persisted by the matching engine.
type SuggestionInput struct {
	ManualTransactionID string
	Confidence          float64
	Method              string
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// ListUnmatchedSynced returns posted, non-transfer synced transactions in scope
// that have no reconciliation_matches row (neither matched, suggested, nor ignored).
func (s *Store) ListUnmatchedSynced(ctx context.Context, scope OwnerScope, limit, offset int) ([]Transaction, int64, error) {
	ownerWhere := "a.owner_type = 'user' AND a.owner_user_id = $1"
	if scope.OwnerType == OwnerTypeHousehold {
		ownerWhere = "a.owner_type = 'household' AND a.owner_household_id = $1"
	}

	query := `SELECT ` + transactionColumns + `, count(*) OVER()
		FROM transactions t
		JOIN accounts a ON a.id = t.account_id
		WHERE ` + ownerWhere + `
			AND a.deleted_at IS NULL
			AND t.deleted_at IS NULL
			AND t.source = 'synced'
			AND t.status = 'posted'
			AND t.type <> 'transfer'
			AND NOT EXISTS (
				SELECT 1 FROM reconciliation_matches rm
				WHERE rm.synced_transaction_id = t.id
			)
		ORDER BY t.date DESC, t.created_at DESC, t.id DESC
		LIMIT $2 OFFSET $3`

	rows, err := s.pool.Query(ctx, query, scope.OwnerID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list unmatched synced: %w", err)
	}
	defer rows.Close()

	list := make([]Transaction, 0, limit)
	var total int64
	for rows.Next() {
		var row transactionRow
		var count int64
		if err := rows.Scan(append(row.dests(), &count)...); err != nil {
			return nil, 0, fmt.Errorf("scan unmatched synced: %w", err)
		}
		list = append(list, row.transaction())
		total = count
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list unmatched synced: %w", err)
	}
	return list, total, nil
}

// ListReconciliationMatches returns reconciliation matches in scope, optionally
// filtered by status ('suggested', 'matched', or 'ignored'), with embedded
// manual and synced transactions.
func (s *Store) ListReconciliationMatches(ctx context.Context, scope OwnerScope, status string, limit, offset int) ([]ReconciliationMatch, int64, error) {
	args := []any{scope.OwnerID}
	where := []string{
		"a.deleted_at IS NULL",
		"st.deleted_at IS NULL",
		"(rm.status = 'ignored' OR mt.id IS NOT NULL)",
	}
	if scope.OwnerType == OwnerTypeHousehold {
		where = append(where, "a.owner_type = 'household'", "a.owner_household_id = $1")
	} else {
		where = append(where, "a.owner_type = 'user'", "a.owner_user_id = $1")
	}
	if status != "" {
		args = append(args, status)
		where = append(where, fmt.Sprintf("rm.status = $%d", len(args)))
	}

	args = append(args, limit, offset)
	query := `SELECT rm.id, rm.manual_transaction_id, rm.synced_transaction_id,
			rm.confidence::float8, rm.method, rm.status, count(*) OVER()
		FROM reconciliation_matches rm
		JOIN transactions st ON st.id = rm.synced_transaction_id
		JOIN accounts a ON a.id = st.account_id
		LEFT JOIN transactions mt ON mt.id = rm.manual_transaction_id AND mt.deleted_at IS NULL
		WHERE ` + strings.Join(where, " AND ") + `
		ORDER BY rm.updated_at DESC, rm.created_at DESC, rm.id DESC
		LIMIT $` + fmt.Sprint(len(args)-1) + ` OFFSET $` + fmt.Sprint(len(args))

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list reconciliation matches: %w", err)
	}
	defer rows.Close()

	list := make([]ReconciliationMatch, 0, limit)
	var total int64
	for rows.Next() {
		var (
			m        ReconciliationMatch
			manualID sql.NullString
			count    int64
		)
		if err := rows.Scan(&m.ID, &manualID, &m.SyncedTransactionID, &m.Confidence, &m.Method, &m.Status, &count); err != nil {
			return nil, 0, fmt.Errorf("scan reconciliation match: %w", err)
		}
		m.ManualTransactionID = stringPtr(manualID)
		list = append(list, m)
		total = count
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list reconciliation matches: %w", err)
	}

	if err := s.hydrateMatchTransactions(ctx, list); err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (s *Store) hydrateMatchTransactions(ctx context.Context, matches []ReconciliationMatch) error {
	if len(matches) == 0 {
		return nil
	}
	idSet := make(map[string]struct{}, len(matches)*2)
	ids := make([]string, 0, len(matches)*2)
	addID := func(id string) {
		if _, ok := idSet[id]; !ok {
			idSet[id] = struct{}{}
			ids = append(ids, id)
		}
	}
	for _, m := range matches {
		addID(m.SyncedTransactionID)
		if m.ManualTransactionID != nil {
			addID(*m.ManualTransactionID)
		}
	}

	query := `SELECT ` + transactionColumns + `
		FROM transactions t
		WHERE t.id = ANY($1::uuid[]) AND t.deleted_at IS NULL`
	rows, err := s.pool.Query(ctx, query, ids)
	if err != nil {
		return fmt.Errorf("hydrate reconciliation transactions: %w", err)
	}
	defer rows.Close()

	byID := make(map[string]Transaction, len(ids))
	for rows.Next() {
		var row transactionRow
		if err := rows.Scan(row.dests()...); err != nil {
			return fmt.Errorf("scan hydrated transaction: %w", err)
		}
		tx := row.transaction()
		byID[tx.ID] = tx
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("hydrate reconciliation transactions: %w", err)
	}

	for i := range matches {
		if tx, ok := byID[matches[i].SyncedTransactionID]; ok {
			txCopy := tx
			matches[i].Synced = &txCopy
		}
		if matches[i].ManualTransactionID != nil {
			if tx, ok := byID[*matches[i].ManualTransactionID]; ok {
				txCopy := tx
				matches[i].Manual = &txCopy
			}
		}
	}
	return nil
}

// GetReconciliationMatch loads a match row along with its synced account's owner scope.
func (s *Store) GetReconciliationMatch(ctx context.Context, id string) (ReconciliationMatch, OwnerScope, error) {
	const query = `SELECT rm.id, rm.manual_transaction_id, rm.synced_transaction_id,
			rm.confidence::float8, rm.method, rm.status,
			a.owner_type, a.owner_user_id, a.owner_household_id
		FROM reconciliation_matches rm
		JOIN transactions st ON st.id = rm.synced_transaction_id
		JOIN accounts a ON a.id = st.account_id
		WHERE rm.id = $1 AND st.deleted_at IS NULL AND a.deleted_at IS NULL`

	var (
		m                ReconciliationMatch
		manualID         sql.NullString
		ownerType        string
		ownerUserID      sql.NullString
		ownerHouseholdID sql.NullString
	)
	err := s.pool.QueryRow(ctx, query, id).Scan(
		&m.ID, &manualID, &m.SyncedTransactionID, &m.Confidence, &m.Method, &m.Status,
		&ownerType, &ownerUserID, &ownerHouseholdID,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return ReconciliationMatch{}, OwnerScope{}, ErrReconcileMatchNotFound
	}
	if err != nil {
		return ReconciliationMatch{}, OwnerScope{}, fmt.Errorf("get reconciliation match: %w", err)
	}
	m.ManualTransactionID = stringPtr(manualID)
	scope := ScopeFromColumns(ownerType, stringPtr(ownerUserID), stringPtr(ownerHouseholdID))
	return m, scope, nil
}

// ConfirmReconciliationMatch promotes a suggested match to matched and removes
// competing suggestions for either transaction.
func (s *Store) ConfirmReconciliationMatch(ctx context.Context, id string) (ReconciliationMatch, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return ReconciliationMatch{}, fmt.Errorf("begin confirm match: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var (
		m        ReconciliationMatch
		manualID sql.NullString
	)
	err = tx.QueryRow(ctx, `SELECT id, manual_transaction_id, synced_transaction_id,
			confidence::float8, method, status
		FROM reconciliation_matches
		WHERE id = $1
		FOR UPDATE`, id).Scan(&m.ID, &manualID, &m.SyncedTransactionID, &m.Confidence, &m.Method, &m.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return ReconciliationMatch{}, ErrReconcileMatchNotFound
	}
	if err != nil {
		return ReconciliationMatch{}, fmt.Errorf("load match for confirm: %w", err)
	}
	if m.Status != ReconcileStatusSuggested || !manualID.Valid {
		return ReconciliationMatch{}, ErrReconcileConflict
	}

	if _, err := tx.Exec(ctx, `DELETE FROM reconciliation_matches
		WHERE id <> $1 AND status = 'suggested'
			AND (synced_transaction_id = $2 OR manual_transaction_id = $3)`,
		m.ID, m.SyncedTransactionID, manualID.String); err != nil {
		return ReconciliationMatch{}, fmt.Errorf("clear competing suggestions: %w", err)
	}

	if _, err := tx.Exec(ctx, `UPDATE reconciliation_matches
		SET status = 'matched', updated_at = now()
		WHERE id = $1`, m.ID); err != nil {
		if isUniqueViolation(err) {
			return ReconciliationMatch{}, ErrReconcileConflict
		}
		return ReconciliationMatch{}, fmt.Errorf("confirm match: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return ReconciliationMatch{}, fmt.Errorf("commit confirm match: %w", err)
	}

	m.ManualTransactionID = stringPtr(manualID)
	m.Status = ReconcileStatusMatched
	list := []ReconciliationMatch{m}
	if err := s.hydrateMatchTransactions(ctx, list); err != nil {
		return ReconciliationMatch{}, err
	}
	return list[0], nil
}

// CreateManualMatch links a synced transaction to a manual transaction as a
// confirmed match, clearing any existing suggestions for either side.
func (s *Store) CreateManualMatch(ctx context.Context, syncedTxID, manualTxID string) (ReconciliationMatch, error) {
	return s.saveMatched(ctx, syncedTxID, manualTxID, ReconcileMethodManual, 1.0)
}

// SaveAutoMatch persists an automatic match produced by the matching engine.
func (s *Store) SaveAutoMatch(ctx context.Context, syncedTxID, manualTxID, method string, confidence float64) (ReconciliationMatch, error) {
	return s.saveMatched(ctx, syncedTxID, manualTxID, method, confidence)
}

func (s *Store) saveMatched(ctx context.Context, syncedTxID, manualTxID, method string, confidence float64) (ReconciliationMatch, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return ReconciliationMatch{}, fmt.Errorf("begin save match: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `DELETE FROM reconciliation_matches
		WHERE status = 'suggested'
			AND (synced_transaction_id = $1 OR manual_transaction_id = $2)`,
		syncedTxID, manualTxID); err != nil {
		return ReconciliationMatch{}, fmt.Errorf("clear suggestions before match: %w", err)
	}

	var m ReconciliationMatch
	var manualID sql.NullString
	err = tx.QueryRow(ctx, `INSERT INTO reconciliation_matches
			(manual_transaction_id, synced_transaction_id, confidence, method, status)
		VALUES ($1, $2, $3, $4, 'matched')
		RETURNING id, manual_transaction_id, synced_transaction_id, confidence::float8, method, status`,
		manualTxID, syncedTxID, confidence, method,
	).Scan(&m.ID, &manualID, &m.SyncedTransactionID, &m.Confidence, &m.Method, &m.Status)
	if err != nil {
		if isUniqueViolation(err) {
			return ReconciliationMatch{}, ErrReconcileConflict
		}
		return ReconciliationMatch{}, fmt.Errorf("insert matched row: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return ReconciliationMatch{}, fmt.Errorf("commit save match: %w", err)
	}

	m.ManualTransactionID = stringPtr(manualID)
	list := []ReconciliationMatch{m}
	if err := s.hydrateMatchTransactions(ctx, list); err != nil {
		return ReconciliationMatch{}, err
	}
	return list[0], nil
}

// IgnoreSyncedTransaction marks a synced transaction as ignored, removing any
// pending suggestions for it. Calling Ignore on an already-ignored transaction
// returns the existing row idempotently; calling it on a matched one returns
// ErrReconcileConflict.
func (s *Store) IgnoreSyncedTransaction(ctx context.Context, syncedTxID string) (ReconciliationMatch, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return ReconciliationMatch{}, fmt.Errorf("begin ignore synced: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var existing ReconciliationMatch
	var manualID sql.NullString
	err = tx.QueryRow(ctx, `SELECT id, manual_transaction_id, synced_transaction_id,
			confidence::float8, method, status
		FROM reconciliation_matches
		WHERE synced_transaction_id = $1 AND status IN ('matched', 'ignored')
		FOR UPDATE`, syncedTxID).Scan(
		&existing.ID, &manualID, &existing.SyncedTransactionID,
		&existing.Confidence, &existing.Method, &existing.Status,
	)
	if err == nil {
		if existing.Status == ReconcileStatusMatched {
			return ReconciliationMatch{}, ErrReconcileConflict
		}
		if err := tx.Commit(ctx); err != nil {
			return ReconciliationMatch{}, fmt.Errorf("commit existing ignore: %w", err)
		}
		existing.ManualTransactionID = stringPtr(manualID)
		list := []ReconciliationMatch{existing}
		if err := s.hydrateMatchTransactions(ctx, list); err != nil {
			return ReconciliationMatch{}, err
		}
		return list[0], nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return ReconciliationMatch{}, fmt.Errorf("check existing ignore: %w", err)
	}

	if _, err := tx.Exec(ctx, `DELETE FROM reconciliation_matches
		WHERE synced_transaction_id = $1 AND status = 'suggested'`, syncedTxID); err != nil {
		return ReconciliationMatch{}, fmt.Errorf("clear suggestions before ignore: %w", err)
	}

	var m ReconciliationMatch
	err = tx.QueryRow(ctx, `INSERT INTO reconciliation_matches
			(manual_transaction_id, synced_transaction_id, confidence, method, status)
		VALUES (NULL, $1, 0, 'manual', 'ignored')
		RETURNING id, manual_transaction_id, synced_transaction_id, confidence::float8, method, status`,
		syncedTxID,
	).Scan(&m.ID, &manualID, &m.SyncedTransactionID, &m.Confidence, &m.Method, &m.Status)
	if err != nil {
		if isUniqueViolation(err) {
			return ReconciliationMatch{}, ErrReconcileConflict
		}
		return ReconciliationMatch{}, fmt.Errorf("insert ignored row: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return ReconciliationMatch{}, fmt.Errorf("commit ignore synced: %w", err)
	}

	m.ManualTransactionID = stringPtr(manualID)
	list := []ReconciliationMatch{m}
	if err := s.hydrateMatchTransactions(ctx, list); err != nil {
		return ReconciliationMatch{}, err
	}
	return list[0], nil
}

// UnignoreSyncedTransaction removes the ignored row for a synced transaction
// so it can be matched again.
func (s *Store) UnignoreSyncedTransaction(ctx context.Context, syncedTxID string) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM reconciliation_matches
		WHERE synced_transaction_id = $1 AND status = 'ignored'`, syncedTxID)
	if err != nil {
		return fmt.Errorf("unignore synced transaction: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrReconcileMatchNotFound
	}
	return nil
}

// ListPendingSyncedForAccount returns posted synced transactions in an account
// that are not yet matched or ignored.
func (s *Store) ListPendingSyncedForAccount(ctx context.Context, accountID string) ([]Transaction, error) {
	query := `SELECT ` + transactionColumns + `
		FROM transactions t
		WHERE t.account_id = $1
			AND t.deleted_at IS NULL
			AND t.source = 'synced'
			AND t.status = 'posted'
			AND NOT EXISTS (
				SELECT 1 FROM reconciliation_matches rm
				WHERE rm.synced_transaction_id = t.id
					AND rm.status IN ('matched', 'ignored')
			)
		ORDER BY t.date ASC, t.created_at ASC, t.id ASC`

	rows, err := s.pool.Query(ctx, query, accountID)
	if err != nil {
		return nil, fmt.Errorf("list pending synced for account: %w", err)
	}
	defer rows.Close()

	var list []Transaction
	for rows.Next() {
		var row transactionRow
		if err := rows.Scan(row.dests()...); err != nil {
			return nil, fmt.Errorf("scan pending synced: %w", err)
		}
		list = append(list, row.transaction())
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list pending synced for account: %w", err)
	}
	return list, nil
}

// ListUnmatchedManualForAccount returns non-scheduled manual transactions in an
// account that have not yet been matched.
func (s *Store) ListUnmatchedManualForAccount(ctx context.Context, accountID string) ([]Transaction, error) {
	query := `SELECT ` + transactionColumns + `
		FROM transactions t
		WHERE t.account_id = $1
			AND t.deleted_at IS NULL
			AND t.source = 'manual'
			AND t.status <> 'scheduled'
			AND NOT EXISTS (
				SELECT 1 FROM reconciliation_matches rm
				WHERE rm.manual_transaction_id = t.id
					AND rm.status = 'matched'
			)
		ORDER BY t.date ASC, t.created_at ASC, t.id ASC`

	rows, err := s.pool.Query(ctx, query, accountID)
	if err != nil {
		return nil, fmt.Errorf("list unmatched manual for account: %w", err)
	}
	defer rows.Close()

	var list []Transaction
	for rows.Next() {
		var row transactionRow
		if err := rows.Scan(row.dests()...); err != nil {
			return nil, fmt.Errorf("scan unmatched manual: %w", err)
		}
		list = append(list, row.transaction())
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list unmatched manual for account: %w", err)
	}
	return list, nil
}

// ReplaceSuggestions replaces all pending suggested rows for a synced transaction.
func (s *Store) ReplaceSuggestions(ctx context.Context, syncedTxID string, suggestions []SuggestionInput) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin replace suggestions: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `DELETE FROM reconciliation_matches
		WHERE synced_transaction_id = $1 AND status = 'suggested'`, syncedTxID); err != nil {
		return fmt.Errorf("clear old suggestions: %w", err)
	}

	for _, sug := range suggestions {
		if _, err := tx.Exec(ctx, `INSERT INTO reconciliation_matches
				(manual_transaction_id, synced_transaction_id, confidence, method, status)
			VALUES ($1, $2, $3, $4, 'suggested')
			ON CONFLICT (synced_transaction_id, manual_transaction_id) WHERE status = 'suggested'
			DO UPDATE SET confidence = EXCLUDED.confidence, method = EXCLUDED.method, updated_at = now()`,
			sug.ManualTransactionID, syncedTxID, sug.Confidence, sug.Method); err != nil {
			return fmt.Errorf("insert suggestion: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit replace suggestions: %w", err)
	}
	return nil
}
