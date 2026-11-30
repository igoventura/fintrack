# Part 06 — Reconciliation (match synced vs. manual)

> Status: ⬜ not started · Depends on: 05

## Goal

Match imported transactions against manual entries and dedupe.

## Context (read these)

- [`../assets/reconciliation.md`](../assets/reconciliation.md) — matching rules.
- [`../assets/database.md`](../assets/database.md) — `reconciliation_matches`.
- [`../assets/api.md`](../assets/api.md) — reconcile endpoints.

## Tasks

- [ ] Migration: `reconciliation_matches`.
- [ ] Backend: matching engine (external_id → amount+date → description suggestion).
- [ ] Backend: `GET /reconcile/unmatched`, `GET /reconcile/suggestions`, `POST /reconcile/match`,
      `POST /reconcile/ignore`.
- [ ] Backend: run matching automatically after each sync.
- [ ] Frontend: reconciliation view (unmatched list, suggested matches, confirm/ignore).
- [ ] Unit tests for the matching engine.

## Acceptance criteria

- A manual transaction matches an imported one and does not double-count.
- Unmatched items can be confirmed/ignored; ignored items are never re-suggested.
