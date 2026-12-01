# Part 05 — Open Finance Sync (Pluggy adapter)

> Status: ⬜ not started · Depends on: 04 · Deferred: Pluggy app is created at kickoff; provider is
> swappable behind an adapter

## Start (kickoff)

1. Open [`../PROJECT.md`](../PROJECT.md); confirm prior parts are ✅.
2. Read the **Context** assets below (only those), then open the matching screen(s) in
   [`../../mockup/index.html`](../../mockup/index.html).
3. `git checkout main && git pull`; verify the **Inputs** exist.
4. Implement the tasks; keep changes inside this part's scope.
5. **UI parity:** build/adjust the frontend against the **UI parity (mockup screens)** list below;
   open the mockup and the app side by side, fix visible differences, and record intentional
   deviations in [`../assets/decisions.md`](../assets/decisions.md).
6. Mark ✅ in the tracker + this doc's Status line; commit.

## Goal

Define a provider-agnostic open-finance port, implement the **Pluggy adapter**, and import
accounts + transactions + investments idempotently through it.

## Inputs (preconditions)

- Part 04 done (authorization + ownership).
- Provider-neutral domain contracts exist (this part defines `openfinance.Provider`; nothing outside
  the adapter imports Pluggy types).
- Pluggy app credentials (`PLUGGY_CLIENT_ID`, `PLUGGY_CLIENT_SECRET` from the dashboard) — create
  the app **at this part's kickoff**, not earlier. Sandbox connectors are available automatically
  to new apps (test creds `user-ok`/`password-ok`, MFA `123456`). If the provider changes, only a
  new adapter is needed.

## Outputs (contracts)

- `openfinance.Provider` port: connect token, list accounts, list transactions, list investments,
  delete item, parse/verify webhook.
- Pluggy adapter (REST client: auth, connect token, items, accounts, transactions, investments)
  implementing that port; provider JSON/statuses stay inside it.
- `POST /api/v1/connections` (with destination `ownerType`/`ownerId`), `GET /api/v1/connections`,
  `POST /api/v1/connections/:id/sync`, `DELETE /api/v1/connections/:id` (disconnect, keep data).
- Idempotent upsert of accounts + transactions + investments (natural keys: `external_account_id`,
  `external_id`) with `connection_id` traceability; `creditData` → credit-card fields,
  `creditCardMetadata` → installment fields, future-dated rows → `status='scheduled'`.
- `POST /api/v1/webhooks/pluggy` (signature-verified by the adapter; can be deferred if sandbox
  lacks webhooks).

## Context (read these)

- [`../assets/architecture.md`](../assets/architecture.md) — open-finance flow (adapter), sync, webhooks.
- [`../assets/database.md`](../assets/database.md) — `connections`; external keys.
- [`../assets/api.md`](../assets/api.md) — connections + webhook endpoints, Connection shape.

## UI parity (mockup screens)

Build and verify these against the mockup before marking the part done:

- `#/connect` — connect-bank flow, connection cards/status and disconnect.
- `#/investments` — read-only position table and per-currency stat cards.
- Account detail — credit-card `creditData` panel; transactions list with synced/installment
  badges and scheduled rows.
- Compare side by side with the mockup at desktop width; record any intentional deviation in
  `decisions.md`.

## Tasks

- [ ] Define `openfinance.Provider` + provider-neutral sync DTOs; keep Pluggy types in the adapter.
- [ ] Obtain a Pluggy app + credentials at kickoff.
- [ ] Backend: Pluggy adapter (auth, connect token, items, accounts, transactions, investments).
- [ ] Backend: `POST /connections` (store itemId + destination owner); `POST /connections/:id/sync`;
      `DELETE /connections/:id`.
- [ ] Backend: idempotent upsert of accounts + transactions + investments (natural keys +
      `connection_id`); map credit-card, installment and scheduled data in the adapter.
- [ ] Backend: webhook endpoint `POST /webhooks/pluggy` (signature-verified; can defer if sandbox
      lacks webhooks).
- [ ] Frontend: "Connect bank" → provider widget → accounts appear; "Sync now" button; sync status;
      investments listed on the Investments screen.

## Acceptance criteria

- Connecting a sandbox institution imports accounts, transactions and investments; the chosen
  owner (personal/household) is applied.
- Credit-card accounts show `creditData`; installments show `n/total`; future rows are `scheduled`.
- Re-sync creates no duplicates (idempotent); disconnect stops syncs and keeps data.
- No Pluggy type appears outside the adapter package (grep the domain packages to confirm).
- Connect, investments and the synced/installment/scheduled transaction UI match the mockup
  (side-by-side check done; intentional deviations recorded).
