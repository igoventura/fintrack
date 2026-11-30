# Part 01 — Authentication

> Status: ⬜ not started · Depends on: 00

## Start (kickoff)

1. Open [`../PROJECT.md`](../PROJECT.md); confirm prior parts are ✅.
2. Read the **Context** assets below (only those).
3. `git checkout main && git pull`; verify the **Inputs** exist.
4. Implement the tasks; keep within this part's scope.
5. Mark ✅ in the tracker + this doc's Status line; commit.

## Goal

Google sign-in via Supabase Auth; backend verifies the JWT and auto-provisions users.

## Inputs (preconditions)

- Part 00 done (repo + docker compose + Vite app).
- A Supabase project (hosted or `supabase start`) with the Google OAuth provider enabled.

## Outputs (contracts)

- `users` table (see `assets/database.md`).
- Auth middleware: verifies Supabase JWT, resolves `sub` → user, sets it in request context.
- `GET /api/v1/me` → `{ id, email, displayName }`; `401` without a valid token.
- Frontend: sign-in button, session persistence, protected routes, sign-out.

## Context (read these)

- [`../assets/architecture.md`](../assets/architecture.md) — auth flow.
- [`../assets/database.md`](../assets/database.md) — `users` table.
- [`../assets/api.md`](../assets/api.md) — conventions, `/me`, User shape.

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
