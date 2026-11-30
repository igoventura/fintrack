# Part 03 — Transactions CRUD

> Status: ⬜ not started · Depends on: 02

## Goal

Manual transaction management with categories and transfers.

## Context (read these)

- [`../assets/domain-model.md`](../assets/domain-model.md) — transaction, category, transfer, money.
- [`../assets/database.md`](../assets/database.md) — `categories`, `transactions`, `transfers`.
- [`../assets/api.md`](../assets/api.md) — transactions/categories endpoints.

## Tasks

- [ ] Migrations: `categories`, `transactions`, `transfers`.
- [ ] Backend: transactions store + handlers (CRUD; filters account/date/category/type/status;
      pagination).
- [ ] Backend: categories store + handlers (CRUD, personal scope).
- [ ] Backend: transfer create/delete (two sides atomically).
- [ ] Frontend: transaction list with filters + pagination; add/edit/delete form; category picker.

## Acceptance criteria

- Manual transaction CRUD with filters and pagination.
- Transfers create/delete both sides atomically.
- Money stored as integer minor units.
