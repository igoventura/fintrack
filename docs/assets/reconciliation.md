# Reconciliation — Matching Rules

Detailed spec for the matching engine. Load for part 06 (Reconciliation).

## Goal

After importing Pluggy transactions, match each against existing manual transactions to avoid
double-counting, and surface unmatched items for the user.

## Match priority

Attempt in order; first hit wins.

1. **Exact external id** — a manual transaction that already recorded the Pluggy transaction id
   matches immediately (confidence 1.0, method `external_id`).
2. **Amount + date** — same account, same signed amount, date within ±3 days (configurable).
   Confidence ≈ 0.9, auto-match, method `amount_date`.
3. **Amount + description** — same amount, description similarity (normalize + edit distance)
   above threshold. Produces a **suggestion** (status `suggested`, method `description`) requiring
   user confirmation.
4. **Unmatched** — becomes a new transaction with `source = pluggy`, plus a suggestion entry the
   user may resolve.

## Statuses

| status | meaning |
|--------|---------|
| `matched` | confirmed link between manual + synced; deduped |
| `suggested` | candidate match awaiting user confirmation |
| `ignored` | user chose to ignore this synced transaction permanently |

## Rules

- Confirmed matches dedupe (no double count).
- `ignored` is keyed by `synced_transaction_id`; ignored items are never re-suggested.
- Matching runs automatically after each sync, and can be re-run on demand.

## Endpoints

- `GET /api/v1/reconcile/unmatched` — synced transactions without a match/ignore.
- `GET /api/v1/reconcile/suggestions` — `suggested` matches awaiting confirmation.
- `POST /api/v1/reconcile/match` — confirm a suggested match (or force a manual link).
- `POST /api/v1/reconcile/ignore` — mark a synced transaction ignored.

## Testing

Unit-test the deterministic rules (external id, amount+date window edges, description threshold)
and the ignore behavior.
