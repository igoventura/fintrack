# Part 01 — Authentication

> Status: ⬜ not started · Depends on: 00

## Goal

Google sign-in via Supabase Auth; backend verifies the JWT and auto-provisions users.

## Context (read these)

- [`../assets/architecture.md`](../assets/architecture.md) — auth flow.
- [`../assets/database.md`](../assets/database.md) — `users` table.
- [`../assets/api.md`](../assets/api.md) — conventions, `/me`.

## Tasks

- [ ] Create/point to a Supabase project (hosted or `supabase start`); enable Google OAuth.
- [ ] Frontend: Supabase client, sign-in button, session persistence, protected route, sign-out.
- [ ] Backend: auth middleware verifying the Supabase JWT (`sub`, `email`).
- [ ] Backend: auto-provision `users` row on first authenticated request.
- [ ] `GET /api/v1/me` returns the current user.
- [ ] Migration: `users` table.

## Acceptance criteria

- Sign in with Google → `/me` returns the user.
- Unauthenticated protected-route requests return `401`.
- Sign-out clears the session.
