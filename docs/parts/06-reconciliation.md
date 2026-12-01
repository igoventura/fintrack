# Part 06 — Reconciliation (match synced vs. manual)

> Status: ⬜ not started · Depends on: 05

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

## UI parity (mockup screens)

Build and verify these against the mockup before marking the part done:

- `#/reconcile` — unmatched synced list, suggested matches, confirm/ignore and ignored section.
- Dashboard/transactions — matched/ignored synced rows and status badges stay consistent.
- Compare side by side with the mockup at desktop width; record any intentional deviation in
  `decisions.md`.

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
- The reconciliation screen matches the mockup (side-by-side check done; intentional deviations
  recorded).
