# Part 04 — Households & Sharing

> Status: ⬜ not started · Depends on: 03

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

## UI parity (mockup screens)

Build and verify these against the mockup before marking the part done:

- `#/households` — household list/detail and member rows (roles, add by e-mail, remove).
- Sidebar **Viewing** switcher — Personal vs each household; the active space scopes every screen.
- Account form/detail and Categories — ownership selection (personal vs shared) and owner badges.
- Each screen must be compared side by side with the mockup at desktop width (and narrow width for
  the shell); record any intentional deviation in `decisions.md`.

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
- The household screens, Viewing switcher and ownership selection match the mockup (side-by-side
  check done; intentional deviations recorded).
