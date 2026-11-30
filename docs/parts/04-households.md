# Part 04 — Households & Sharing

> Status: ⬜ not started · Depends on: 03

## Goal

The "both" ownership model: personal and shared accounts, with roles and authorization.

## Context (read these)

- [`../assets/domain-model.md`](../assets/domain-model.md) — household, membership, ownership.
- [`../assets/database.md`](../assets/database.md) — `households`, `household_members`, owner cols.
- [`../assets/architecture.md`](../assets/architecture.md) — authorization model.
- [`../assets/api.md`](../assets/api.md) — households endpoints.

## Tasks

- [ ] Migrations: `households`, `household_members`; add `owner_type`/`owner_*` to `accounts` and
      `categories`.
- [ ] Backend: households CRUD; membership (invite/accept, roles, remove).
- [ ] Backend: authorization layer — resolve caller scopes; enforce read/write per role.
- [ ] Backend: account/category ownership toggle (`user`/`household`).
- [ ] Frontend: household management UI; account ownership selection (personal/shared).

## Acceptance criteria

- Two users can share an account; non-members get `403`.
- Role rules enforced (architecture §Authorization).
