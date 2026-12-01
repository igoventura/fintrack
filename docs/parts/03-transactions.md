# Part 03 — Transactions CRUD

> Status: ⬜ not started · Depends on: 02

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

- [ ] Migrations: `categories`, `transactions`, `transfers`.
- [ ] Backend: extend account soft-delete to cascade the account's transactions and transfers
      (deferred from Part 02, where the tables do not exist yet).
- [ ] Backend: transactions store + handlers (CRUD; filters account/date/category/type/status;
      pagination).
- [ ] Backend: categories store + handlers (CRUD, personal scope).
- [ ] Backend: transfer create/delete (two sides atomically, same currency).
- [ ] Frontend: transaction list with filters + pagination; add/edit/delete form; category picker;
      scheduled rows + `3/12` installment badge.

## Acceptance criteria

- Manual transaction CRUD with filters and pagination.
- Transfers create/delete both sides atomically; mismatched currencies rejected.
- Scheduled transactions appear in "Upcoming" but not in balances/spend totals.
- Money stored as integer minor units.
