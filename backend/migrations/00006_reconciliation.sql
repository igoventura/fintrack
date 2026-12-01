-- +goose Up
CREATE TABLE reconciliation_matches (
    id                    uuid         PRIMARY KEY DEFAULT gen_random_uuid(),
    manual_transaction_id uuid         REFERENCES transactions(id),
    synced_transaction_id uuid         NOT NULL REFERENCES transactions(id),
    confidence            numeric(3,2) NOT NULL CHECK (confidence >= 0 AND confidence <= 1),
    method                text         NOT NULL CHECK (method IN ('external_id', 'amount_date', 'description', 'manual')),
    status                text         NOT NULL CHECK (status IN ('matched', 'suggested', 'ignored')),
    created_at            timestamptz  NOT NULL DEFAULT now(),
    updated_at            timestamptz  NOT NULL DEFAULT now(),
    CHECK (status = 'ignored' OR manual_transaction_id IS NOT NULL)
);

CREATE UNIQUE INDEX reconciliation_matches_synced_final_idx
    ON reconciliation_matches (synced_transaction_id)
    WHERE status IN ('matched', 'ignored');

CREATE UNIQUE INDEX reconciliation_matches_manual_matched_idx
    ON reconciliation_matches (manual_transaction_id)
    WHERE status = 'matched';

CREATE UNIQUE INDEX reconciliation_matches_suggested_pair_idx
    ON reconciliation_matches (synced_transaction_id, manual_transaction_id)
    WHERE status = 'suggested';

CREATE INDEX reconciliation_matches_status_idx
    ON reconciliation_matches (status);

-- +goose Down
DROP TABLE reconciliation_matches;
