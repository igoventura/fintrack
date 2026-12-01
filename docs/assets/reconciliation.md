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
4. **Unmatched** — the synced transaction stays as a normal `source = pluggy` transaction and is
   listed by `GET /reconcile/unmatched`; no `reconciliation_matches` row is created until the user
   matches or ignores it.

**Scope:** only `source='pluggy'` transactions with `status='posted'` participate. `scheduled`
rows are skipped until they post. `type='transfer'` transactions are excluded except for the exact
external-id rule (rule 1).

## Statuses

| status | meaning |
|--------|---------|
| `matched` | confirmed link between manual + synced; deduped |
| `suggested` | candidate match awaiting user confirmation |
| `ignored` | user chose to ignore this synced transaction permanently |

## Rules

- Confirmed matches dedupe (no double count).
- A `suggested` row always points at a manual transaction (`manual_transaction_id`); the only
  status without one is `ignored` on an unmatched synced row.
- Auto-match (no user step) only when **exactly one** candidate exists; otherwise emit suggestions.
- `ignored` is keyed by `synced_transaction_id`; ignored items are never re-suggested until the
  user un-ignores them.
- At most one match row per synced transaction (`status IN ('matched','ignored')` unique) and one
  `matched` row per manual transaction.
- Matching runs automatically after each sync, and can be re-run on demand.

## Endpoints

- `GET /api/v1/reconcile/unmatched` — synced transactions without a match/ignore.
- `GET /api/v1/reconcile/suggestions` — `suggested` matches awaiting confirmation.
- `POST /api/v1/reconcile/match` — confirm a suggested match (or force a manual link).
- `POST /api/v1/reconcile/ignore` — mark a synced transaction ignored.
- `POST /api/v1/reconcile/unignore` — reverse an ignore (the synced transaction becomes matchable
  again).

## Testing

Unit-test the deterministic rules (external id, amount+date window edges, description threshold)
and the ignore behavior.
