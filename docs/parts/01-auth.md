# Part 01 — Authentication

> Status: ✅ done · Depends on: 00

## Start (kickoff)

1. Open [`../PROJECT.md`](../PROJECT.md); confirm prior parts are ✅.
2. Read the **Context** assets below (only those), then open the matching screen(s) in
   [`../../mockup/index.html`](../../mockup/index.html).
3. `git checkout main && git pull`; verify the **Inputs** exist.
4. Implement the tasks; match the mockup's layout and flows; keep within this part's scope.
5. Mark ✅ in the tracker + this doc's Status line; commit.

## Goal

Google sign-in via Supabase Auth; backend verifies the JWT and auto-provisions users.

## Inputs (preconditions)

- Part 00 done (repo + docker compose + Vite app).
- A **local Supabase stack** (`supabase init` + `supabase start`, Docker via Rancher Desktop) with
  the Google OAuth provider enabled. Decided for dev; a hosted project can be swapped in for deploy
  by changing env vars — JWT verification is identical (JWKS).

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

- [x] `supabase init` (commit `supabase/config.jsonc`), `supabase start` (Windows + Rancher
      Desktop 2: `supabase start -x studio` — see architecture → Local dev); set `auth.site_url`
      and `auth.additional_redirect_urls` for `http://localhost:5173`, enable
      `auth.external.google` (secret via `env(SUPABASE_AUTH_EXTERNAL_GOOGLE_SECRET)`; local Google
      sign-in also needs `skip_nonce_check: true`). Keep email/password enabled for dev testing.
- [x] Frontend: Supabase client, sign-in button, session persistence, protected route, sign-out.
- [x] Backend: auth middleware verifying the Supabase JWT via JWKS (issuer/audience; HS256
      fallback), extracting `sub` and `email`.
- [x] Backend: auto-provision `users` row on first authenticated request.
- [x] `GET /api/v1/me` returns the current user.
- [x] Migration: `users` table.

## Acceptance criteria

- Sign in with Google → `/me` returns the user.
- Unauthenticated protected-route requests return `401`.
- Sign-out clears the session.
- `supabase start` boots the local stack and the backend verifies its JWTs without extra config
  (`-x studio` on Windows + Rancher Desktop 2 is acceptable).

## Result (verified)

- **Supabase:** `supabase start -x studio` boots; `auth.site_url` is `http://localhost:5173`,
  redirect URLs cover `localhost`/`127.0.0.1` on 5173; Google is enabled with `env()` client
  id/secret references and `skip_nonce_check: true`. The stack serves an ES256 JWKS at
  `/auth/v1/.well-known/jwks.json`; local tokens use `iss=http://127.0.0.1:54321/auth/v1` and
  `aud=authenticated`.
- **Backend:** embedded goose migration `00001_users.sql` applies at startup; `GET /api/v1/me`
  returns `401 UNAUTHENTICATED` without a token, and with a token verifies the JWT via JWKS,
  upserts the `users` row (`supabase_id` = `sub`) and returns `{ id, email, displayName }`. Verified
  with `go run` (127.0.0.1) and inside compose (`host.docker.internal` JWKS + issuer override), and
  the access log carries `user_id`. `go test ./...` + `golangci-lint run ./...` clean.
- **Frontend:** signed-out visits to `/` redirect to `/login`; e-mail/password sign-in (dev path,
  keeps confirmations off) authenticates, the `/me` card renders, the session survives a reload,
  sign-out clears the stored session and `/` bounces back to `/login`; Google button wired to
  `signInWithOAuth`. `bun run lint`, `bun run format:check`, `bun run build` clean; no browser
  console errors.
- **Not exercised:** a real Google round-trip — no OAuth client id/secret exists yet (Google Cloud
  → OAuth client, redirect `http://127.0.0.1:54321/auth/v1/callback`). E-mail/password proves the
  same token → `/me` path; add the credentials to `.env` and restart Supabase to complete it.
