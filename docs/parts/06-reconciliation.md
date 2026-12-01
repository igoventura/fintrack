# Part 06 — Reconciliation (match synced vs. manual)

> Status: ⬜ not started · Depends on: 05

## Start (kickoff)

1. Open [`../PROJECT.md`](../PROJECT.md); confirm prior parts are ✅.
2. Read the **Context** assets below (only those), then open the matching screen(s) in
   [`../../mockup/index.html`](../../mockup/index.html).
3. `git checkout main && git pull`; verify the **Inputs** exist.
4. Implement the tasks; match the mockup's layout and flows; keep within this part's scope.
5. Mark ✅ in the tracker + this doc's Status line; commit.

## Goal

Match imported transactions against manual entries and dedupe.

## Inputs (preconditions)

- Part 05 done: synced transactions exist with `source='synced'` + `external_id`.

## Outputs (contracts)

- `reconciliation_matches` table.
- Matching engine implementing `assets/reconciliation.md`.
- `GET /reconcile/unmatched`, `GET /reconcile/suggestions`, `POST /reconcile/match`,
  `POST /reconcile/ignore`, `POST /reconcile/unignore` per `assets/api.md`.
- Matching runs automatically after each sync; scheduled transactions and transfers (except exact
  external id) are excluded.

## Context (read these)

- [`../assets/reconciliation.md`](../assets/reconciliation.md) — matching rules.
- [`../assets/database.md`](../assets/database.md) — `reconciliation_matches`.
- [`../assets/api.md`](../assets/api.md) — reconcile endpoints + ReconciliationMatch shape.

## Tasks

- [ ] Migration: `reconciliation_matches`.
- [ ] Backend: matching engine (external_id → amount+date → description suggestion).
- [ ] Backend: `GET /reconcile/unmatched`, `GET /reconcile/suggestions`, `POST /reconcile/match`,
      `POST /reconcile/ignore`, `POST /reconcile/unignore`.
- [ ] Backend: run matching automatically after each sync.
- [ ] Frontend: reconciliation view (unmatched list, suggested matches, confirm/ignore).
- [ ] Unit tests for the matching engine.

## Acceptance criteria

- A manual transaction matches an imported one and does not double-count.
- Unmatched items can be confirmed/ignored; ignored items are never re-suggested until un-ignored.
- Auto-match happens only when exactly one candidate exists.
