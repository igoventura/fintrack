# Part 07 — Hardening & Polish

> Status: ⬜ not started · Depends on: 06

## Start (kickoff)

1. Open [`../PROJECT.md`](../PROJECT.md); confirm prior parts are ✅.
2. Read the **Context** assets below (only those), then open the matching screen(s) in
   [`../../mockup/index.html`](../../mockup/index.html).
3. `git checkout main && git pull`; verify the **Inputs** exist.
4. Implement the tasks; match the mockup's layout and flows; keep within this part's scope.
5. Mark ✅ in the tracker + this doc's Status line; commit.

## Goal

Production-readiness for v1.

## Inputs (preconditions)

- Parts 00–06 done.

## Outputs (contracts)

- Full test coverage (matching engine, money handling, API integration tests).
- CI (build + lint + test).
- Consistent error envelope + validation across all handlers (per `assets/api.md`).
- Pagination everywhere; indexes verified.
- Structured logging with request ids.

## Context (read these)

- [`../assets/architecture.md`](../assets/architecture.md) — security, observability.
- [`../assets/api.md`](../assets/api.md) — error envelope, pagination.
- [`../assets/decisions.md`](../assets/decisions.md) — open questions to revisit.

## Tasks

- [ ] Full test coverage: matching engine, money handling, API integration tests.
- [ ] Consistent error envelope + validation across all handlers.
- [ ] Pagination everywhere; verify indexes against query plans.
- [ ] CI (build + lint + test) via GitHub Actions.
- [ ] Structured logging with request ids across middleware.
- [ ] Complete `.env.example`; verify quickstart end-to-end.

## Acceptance criteria

- CI green; all prior parts' acceptance criteria still pass.
