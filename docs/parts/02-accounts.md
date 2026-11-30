# Part 02 — Accounts CRUD

> Status: ⬜ not started · Depends on: 01

## Goal

Manage accounts and credit cards (personal scope first; household scope lands in part 04).

## Context (read these)

- [`../assets/domain-model.md`](../assets/domain-model.md) — account entity, types, ownership.
- [`../assets/database.md`](../assets/database.md) — `accounts` table.
- [`../assets/api.md`](../assets/api.md) — accounts endpoints.

## Tasks

- [ ] Migration: `accounts`.
- [ ] Backend: accounts store + handlers (list/create/get/update/soft-delete).
- [ ] Backend: ownership scoping to the current user.
- [ ] Frontend: accounts list; create/edit form with credit-card fields (`type`, `credit_limit`);
      delete confirmation.
- [ ] Tests for account handlers (scoping + validation).

## Acceptance criteria

- Full CRUD persisted; credit cards show `credit_limit`.
- A user cannot access another user's accounts (`403`/`404`).
