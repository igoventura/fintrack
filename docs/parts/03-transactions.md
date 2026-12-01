# Part 03 — Transactions CRUD

> Status: ✅ done · Depends on: 02

## Start (kickoff)

1. Open [`../PROJECT.md`](../PROJECT.md); confirm prior parts are ✅.
2. Read the **Context** assets below (only those), then open the matching screen(s) in
   [`../../mockup/index.html`](../../mockup/index.html).
3. `git checkout main && git pull`; verify the **Inputs** exist.
4. Implement the tasks; match the mockup's layout and flows; keep within this part's scope.
5. Mark ✅ in the tracker + this doc's Status line; commit.

## Goal

Manual transaction management with categories and transfers.

## Inputs (preconditions)

- Part 02 done: `accounts` table + accounts CRUD.

## Outputs (contracts)

- `categories`, `transactions`, `transfers` tables (categories with owner columns; transaction
  installment metadata + `status='scheduled'` + `posted_at`).
- Transactions endpoints (CRUD + filters + pagination) matching `assets/api.md` Transaction shape
  and `TxQuery`; scheduled rows excluded from balances/spend.
- Categories endpoints (CRUD, personal scope); delete nulls `category_id`.
- Transfer create/delete (`POST/DELETE /api/v1/transfers`, both sides atomically, same currency).

## Context (read these)

- [`../assets/domain-model.md`](../assets/domain-model.md) — transaction, category, transfer, money.
- [`../assets/database.md`](../assets/database.md) — `categories`, `transactions`, `transfers`.
- [`../assets/api.md`](../assets/api.md) — transactions/categories endpoints + shapes.

## Tasks

- [x] Migrations: `categories`, `transactions`, `transfers`.
- [x] Backend: extend account soft-delete to cascade the account's transactions and transfers
      (deferred from Part 02, where the tables do not exist yet).
- [x] Backend: transactions store + handlers (CRUD; filters account/date/category/type/status;
      pagination).
- [x] Backend: categories store + handlers (CRUD, personal scope).
- [x] Backend: transfer create/delete (two sides atomically, same currency).
- [x] Frontend: transaction list with filters + pagination; add/edit/delete form; category picker;
      scheduled rows + `3/12` installment badge.

## Acceptance criteria

- Manual transaction CRUD with filters and pagination.
- Transfers create/delete both sides atomically; mismatched currencies rejected.
- Scheduled transactions appear in "Upcoming" but not in balances/spend totals.
- Money stored as integer minor units.

## Result (verified)

- **Migration** `00003_transactions.sql`: `categories` (owner exclusivity, self parent FK,
  soft delete), `transactions` (signed `bigint` minor units, account FK, category/creator FKs,
  type/status/source checks, installment checks, `posted_at`, tags, partial unique
  `(account_id, external_id)` for synced rows, `(account_id, date)` and installment-group indexes)
  and `transfers` (one link per leg, distinct legs, cascading FKs).
- **Backend**: `/api/v1/transactions` list (filters account/date/category/type/status/search,
  `{ data, meta }` pagination, scheduled rows excluded by default), create (`201`),
  get/patch/delete; `/api/v1/categories` list/create/patch/delete (delete nulls `category_id` on
  the category's transactions); `/api/v1/transfers` create (`201`, both legs + link written in one
  transaction, same currency enforced) and delete (`204`, both legs soft-deleted + link removed).
  Every query scopes through `accounts.owner_type='user' AND owner_user_id=<caller>`; foreign or
  absent rows return `404`. Currency is derived from the account (mismatch → `400`), transfer legs
  cannot be edited directly (`409`, managed via `/transfers`), and account soft-delete now cascades
  its transactions and any transfer pairs. Handler tests cover validation, scoping, pagination,
  filters, nullable PATCH semantics, transfer currency rules and malformed ids.
- **Frontend**: mockup dashboard (per-currency totals, Upcoming, Recent, disabled "Connect bank");
  transaction list with Upcoming section, filter card, paginated table and transfer-pair delete;
  add/edit form (account/type/amount/date/description/category/status/note/tags, sign from type);
  transfer form (same-currency target list); categories page (add, inline rename, delete); account
  detail transactions table. Nav enables Transactions and Categories.
- **Mockup parity**: opened `mockup/` and the app side by side for Dashboard, Transactions, New
  transaction, New transfer, Categories and Account detail. Fixed the filter card layout, colored
  type/status/installment badges, plain form cards, `income` default, Upcoming heading and empty
  states. Intentional deviations: back links, "Actions" table header (established by Part 02),
  mock-only `Reset`, and future nav/actions disabled.
- **Verified** with local Supabase + `go run`: live CRUD/filter/pagination round-trip; scheduled
  rows excluded from the default list and present in Upcoming; installment metadata renders `3/12`;
  transfer mismatch and same-account rejections; category delete clears `categoryId`; transfer
  delete removes both legs; account delete cascades transactions and both transfer legs. Browser
  (in-app Chromium): create/edit/delete transaction, create/delete transfer, add/rename/delete
  category, filters, and Next/Prev pagination (10 rows then 8 of 18); no console errors.
  `mise run check` and Prettier clean.
- **Not exercised**: sync-populated fields (`source='synced'`, external ids) belong to Part 05.
