-- Credit-card statement closing day (1-31). Statement periods are derived from
-- it on the client; there is still no statements table. Synced cards are
-- pre-filled from the provider close date; users can override it.

-- +goose Up
ALTER TABLE accounts
    ADD COLUMN statement_close_day smallint
        CHECK (statement_close_day IS NULL OR statement_close_day BETWEEN 1 AND 31);

ALTER TABLE accounts ADD CONSTRAINT accounts_statement_close_day_credit_card_only
    CHECK (type = 'credit_card' OR statement_close_day IS NULL);

UPDATE accounts
   SET statement_close_day = EXTRACT(DAY FROM balance_close_date)::smallint
 WHERE type = 'credit_card' AND balance_close_date IS NOT NULL;

-- +goose Down
ALTER TABLE accounts DROP CONSTRAINT IF EXISTS accounts_statement_close_day_credit_card_only;
ALTER TABLE accounts DROP COLUMN IF EXISTS statement_close_day;
