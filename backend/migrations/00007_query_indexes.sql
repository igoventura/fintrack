-- +goose Up
-- Part 07 hardening: targeted indexes for hot list/reconciliation query plans.

-- Supports paginated transaction listing and unmatched-synced scans per account
-- without visiting soft-deleted rows.
CREATE INDEX transactions_account_active_date_idx
    ON transactions (account_id, date DESC, created_at DESC)
    WHERE deleted_at IS NULL;

-- Supports fast cleanup in DeleteTransaction and manual-side match lookups
-- across all statuses (including suggested rows, which are excluded from the
-- matched-only partial unique index).
CREATE INDEX reconciliation_matches_manual_idx
    ON reconciliation_matches (manual_transaction_id)
    WHERE manual_transaction_id IS NOT NULL;

-- +goose Down
DROP INDEX reconciliation_matches_manual_idx;
DROP INDEX transactions_account_active_date_idx;
