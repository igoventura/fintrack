# Part 04 — Households & Sharing

> Status: ⬜ not started · Depends on: 03

## Start (kickoff)

1. Open [`../PROJECT.md`](../PROJECT.md); confirm prior parts are ✅.
2. Read the **Context** assets below (only those), then open the matching screen(s) in
   [`../../mockup/index.html`](../../mockup/index.html).
3. `git checkout main && git pull`; verify the **Inputs** exist.
4. Implement the tasks; match the mockup's layout and flows; keep within this part's scope.
5. Mark ✅ in the tracker + this doc's Status line; commit.

## Goal

The "both" ownership model: personal and shared accounts, with roles and authorization.

## Inputs (preconditions)

- Part 03 done: `accounts` + `categories` tables (already include owner columns).

## Outputs (contracts)

- `households`, `household_members` tables.
- Households CRUD + membership endpoints (direct-add an existing user by email in v1, roles,
  remove) per `assets/api.md`.
- Authorization layer: resolve caller scopes; enforce read/write per role.
- Household ownership on accounts/categories (`owner_type='household'`).

## Context (read these)

- [`../assets/domain-model.md`](../assets/domain-model.md) — household, membership, ownership.
- [`../assets/database.md`](../assets/database.md) — `households`, `household_members`.
- [`../assets/architecture.md`](../assets/architecture.md) — authorization model.
- [`../assets/api.md`](../assets/api.md) — households endpoints + Household/Membership shapes.

## Tasks

- [ ] Migrations: `households`, `household_members` (and the deferred FK from
      `accounts.owner_household_id` / `categories.owner_household_id`).
- [ ] Backend: households CRUD; membership (direct-add by email, roles, remove).
- [ ] Backend: authorization layer — resolve caller scopes; enforce read/write per role.
- [ ] Backend: account/category ownership toggle (`user`/`household`).
- [ ] Frontend: household management UI; account ownership selection (personal/shared).

## Acceptance criteria

- Two users can share an account; non-members get `403`.
- Role rules enforced (architecture §Authorization); household delete is blocked while shared
  accounts exist.
