# Part 02 — Accounts CRUD

> Status: ⬜ not started · Depends on: 01

## Start (kickoff)

1. Open [`../PROJECT.md`](../PROJECT.md); confirm prior parts are ✅.
2. Read the **Context** assets below (only those).
3. `git checkout main && git pull`; verify the **Inputs** exist.
4. Implement the tasks; keep within this part's scope.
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

- [ ] Migration: `accounts`.
- [ ] Backend: accounts store + handlers (list/create/get/update/soft-delete).
- [ ] Backend: ownership scoping to the current user (`owner_type='user'`).
- [ ] Frontend: accounts list; create/edit form with credit-card fields (`type`, `credit_limit`);
      credit-card detail panel for read-only Pluggy fields; delete confirmation.
- [ ] Tests for account handlers (scoping + validation).

## Acceptance criteria

- Full CRUD persisted; credit cards show `credit_limit` (and `creditCard` fields when synced).
- A user cannot access another user's accounts (`403`/`404`).
