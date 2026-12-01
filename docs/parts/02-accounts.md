# Part 02 — Accounts CRUD

> Status: ✅ done · Depends on: 01

## Start (kickoff)

1. Open [`../PROJECT.md`](../PROJECT.md); confirm prior parts are ✅.
2. Read the **Context** assets below (only those), then open the matching screen(s) in
   [`../../mockup/index.html`](../../mockup/index.html).
3. `git checkout main && git pull`; verify the **Inputs** exist.
4. Implement the tasks; match the mockup's layout and flows; keep within this part's scope.
5. Mark ✅ in the tracker + this doc's Status line; commit.

## Goal

Manage accounts and credit cards (personal scope; household scope lands in part 04).

## Inputs (preconditions)

- Part 01 done: auth middleware, `users` table, current user available in request context.

## Outputs (contracts)

- `accounts` table including `owner_type`/`owner_user_id`/`owner_household_id` (personal only for
  now), credit-card fields (`credit_limit` + read-only `creditData` columns), and
  `connection_id` (nullable; populated in part 05).
- Accounts endpoints (`list/create/get/patch/delete`) matching `assets/api.md` Account shape.
- Personal ownership scoping: a user only sees their own accounts. Delete is a soft delete that
  cascades to the account's transactions.

## Context (read these)

- [`../assets/domain-model.md`](../assets/domain-model.md) — account entity, types, ownership.
- [`../assets/database.md`](../assets/database.md) — `accounts` table.
- [`../assets/api.md`](../assets/api.md) — accounts endpoints + Account/AccountInput shapes.

## Tasks

- [x] Migration: `accounts`.
- [x] Backend: accounts store + handlers (list/create/get/update/soft-delete).
- [x] Backend: ownership scoping to the current user (`owner_type='user'`).
- [x] Frontend: accounts list; create/edit form with credit-card fields (`type`, `credit_limit`);
      credit-card detail panel for read-only Pluggy fields; delete confirmation.
- [x] Tests for account handlers (scoping + validation).

## Acceptance criteria

- Full CRUD persisted; credit cards show `credit_limit` (and `creditCard` fields when synced).
- A user cannot access another user's accounts (`403`/`404`).

## Result (verified)

- **Migration** `00002_accounts.sql`: owner columns, credit-card/`creditData` columns, owner
  exclusivity, credit-fields-only-for-credit-cards, type/currency/status checks, partial unique
  `(source, external_account_id)` and owner indexes. `connection_id` waits for Part 05; the
  `owner_household_id` FK waits for Part 04 (recorded in `database.md` + `decisions.md`).
- **Backend**: `/api/v1/accounts` list (paginated `{ data, meta }`, personal scope), create (`201`),
  get, patch (merged; leaving `credit_card` clears credit-only values) and soft delete (`204`).
  Every query filters `owner_type='user' AND owner_user_id=<caller> AND deleted_at IS NULL`;
  another user's id returns `404`. Bad input returns `400 VALIDATION_ERROR`; household scope/owner
  is rejected until Part 04. Handler tests cover scoping, validation and ownership.
- **Frontend**: app layout/nav; accounts list; create/edit form (`type`, `creditLimit`, money parsed
  to minor units); detail page with balance/limit cards and a read-only credit-card panel; delete
  confirmations on list and detail.
- **Mockup parity**: the shared shell now matches `mockup/` (dark left sidebar with brand, Viewing
  switcher, vertical nav and user block), with mockup-aligned theme tokens (indigo primary,
  light-blue-gray background), page headers/actions and table styling. Future frontend work must
  follow the same convention (see `PROJECT.md`).
- **Verified** with local Supabase + `go run`: migration applied, CRUD round-trip, a second user
  sees an empty list and gets `404` on GET/PATCH of the first user's account, invalid currency gets
  `400`, and a soft delete hides the row while keeping `deleted_at`. Browser (in-app Chromium):
  e-mail sign-in, list, create (`1234.56` → `123456`), edit, delete confirmation and the credit
  panel rendering provider fields (seeded directly in SQL); no console errors. `go test ./...`,
  `golangci-lint run ./...`, `bun run lint`, `bun run format:check` and `bun run build` clean.
- **Not exercised**: a real provider sync populates `creditData` in Part 05. Account-delete
  cascade to transactions ships with `transactions` in Part 03.
