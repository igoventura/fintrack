# Part 05 — Pluggy Integration (read-only sync)

> Status: ⬜ not started · Depends on: 04 · **Blocked: Pluggy sandbox credentials**

## Start (kickoff)

1. Open [`../PROJECT.md`](../PROJECT.md); confirm prior parts are ✅.
2. Read the **Context** assets below (only those).
3. `git checkout main && git pull`; verify the **Inputs** exist.
4. Implement the tasks; keep within this part's scope.
5. Mark ✅ in the tracker + this doc's Status line; commit.

## Goal

Connect a bank via Pluggy and import accounts + transactions idempotently.

## Inputs (preconditions)

- Part 04 done (authorization + ownership).
- Pluggy sandbox credentials (`PLUGGY_CLIENT_ID`, `PLUGGY_CLIENT_SECRET`) — **blocking**.

## Outputs (contracts)

- Pluggy REST client (auth, connect token, items, accounts, transactions).
- `POST /api/v1/connections`, `GET /api/v1/connections`, `POST /api/v1/connections/:id/sync`.
- Idempotent upsert of accounts + transactions (natural keys: `pluggy_account_id`, `external_id`).
- `POST /api/v1/webhooks/pluggy` (signature-verified; can be deferred if sandbox lacks webhooks).

## Context (read these)

- [`../assets/architecture.md`](../assets/architecture.md) — Pluggy connect/sync/webhook flow.
- [`../assets/database.md`](../assets/database.md) — `pluggy_connections`; external keys.
- [`../assets/api.md`](../assets/api.md) — connections + webhook endpoints, Connection shape.

## Tasks

- [ ] Obtain Pluggy sandbox credentials (blocking).
- [ ] Backend: Pluggy REST client (auth, connect token, items, accounts, transactions).
- [ ] Backend: `POST /connections` (store itemId); `POST /connections/:id/sync`.
- [ ] Backend: idempotent upsert of accounts + transactions (natural keys).
- [ ] Backend: webhook endpoint `POST /webhooks/pluggy` (signature-verified; can defer if sandbox
      lacks webhooks).
- [ ] Frontend: "Connect bank" → Pluggy widget → accounts appear; "Sync now" button; sync status.

## Acceptance criteria

- Connecting a sandbox institution imports accounts and transactions.
- Re-sync creates no duplicates (idempotent).
