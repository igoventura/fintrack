# Part 05 — Pluggy Integration (read-only sync)

> Status: ⬜ not started · Depends on: 04 · **Blocked: Pluggy app credentials** (sandbox connectors are automatic once an app exists)

## Start (kickoff)

1. Open [`../PROJECT.md`](../PROJECT.md); confirm prior parts are ✅.
2. Read the **Context** assets below (only those).
3. `git checkout main && git pull`; verify the **Inputs** exist.
4. Implement the tasks; keep within this part's scope.
5. Mark ✅ in the tracker + this doc's Status line; commit.

## Goal

Connect a bank via Pluggy and import accounts + transactions + investments idempotently.

## Inputs (preconditions)

- Part 04 done (authorization + ownership).
- Pluggy app credentials (`PLUGGY_CLIENT_ID`, `PLUGGY_CLIENT_SECRET` from the dashboard) —
  **blocking**. Sandbox connectors are available automatically to new apps (test creds
  `user-ok`/`password-ok`, MFA `123456`).

## Outputs (contracts)

- Pluggy REST client (auth, connect token, items, accounts, transactions, investments).
- `POST /api/v1/connections` (with destination `ownerType`/`ownerId`), `GET /api/v1/connections`,
  `POST /api/v1/connections/:id/sync`, `DELETE /api/v1/connections/:id` (disconnect, keep data).
- Idempotent upsert of accounts + transactions + investments (natural keys: `pluggy_account_id`,
  `external_id`) with `connection_id` traceability; `creditData` → credit-card fields,
  `creditCardMetadata` → installment fields, future-dated rows → `status='scheduled'`.
- `POST /api/v1/webhooks/pluggy` (signature-verified; can be deferred if sandbox lacks webhooks).

## Context (read these)

- [`../assets/architecture.md`](../assets/architecture.md) — Pluggy connect/sync/webhook flow.
- [`../assets/database.md`](../assets/database.md) — `pluggy_connections`; external keys.
- [`../assets/api.md`](../assets/api.md) — connections + webhook endpoints, Connection shape.

## Tasks

- [ ] Obtain a Pluggy app + credentials (blocking).
- [ ] Backend: Pluggy REST client (auth, connect token, items, accounts, transactions, investments).
- [ ] Backend: `POST /connections` (store itemId + destination owner); `POST /connections/:id/sync`;
      `DELETE /connections/:id`.
- [ ] Backend: idempotent upsert of accounts + transactions + investments (natural keys +
      `connection_id`); map credit-card, installment and scheduled data.
- [ ] Backend: webhook endpoint `POST /webhooks/pluggy` (signature-verified; can defer if sandbox
      lacks webhooks).
- [ ] Frontend: "Connect bank" → Pluggy widget → accounts appear; "Sync now" button; sync status;
      investments listed on the Investments screen.

## Acceptance criteria

- Connecting a sandbox institution imports accounts, transactions and investments; the chosen
  owner (personal/household) is applied.
- Credit-card accounts show `creditData`; installments show `n/total`; future rows are `scheduled`.
- Re-sync creates no duplicates (idempotent); disconnect stops syncs and keeps data.
