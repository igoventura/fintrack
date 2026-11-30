# Part 07 — Hardening & Polish

> Status: ⬜ not started · Depends on: 06

## Goal

Production-readiness for v1.

## Context (read these)

- [`../assets/architecture.md`](../assets/architecture.md) — security, observability.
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
