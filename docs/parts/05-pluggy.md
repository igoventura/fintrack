# Part 05 — Pluggy Integration (read-only sync)

> Status: ⬜ not started · Depends on: 04 · **Blocked: Pluggy sandbox credentials**

## Goal

Connect a bank via Pluggy and import accounts + transactions idempotently.

## Context (read these)

- [`../assets/architecture.md`](../assets/architecture.md) — Pluggy connect/sync/webhook flow.
- [`../assets/database.md`](../assets/database.md) — `pluggy_connections`; `accounts`/`transactions`
  external keys.
- [`../assets/api.md`](../assets/api.md) — connections + webhook endpoints.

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
