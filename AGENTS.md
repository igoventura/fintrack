# AGENTS.md

## Start here

- Read `.handoff.md` first (if present), then `docs/PROJECT.md` and the active
  `docs/parts/NN-*.md`. Work one part at a time; keep changes inside its scope.
- `mockup/` is the **UI/UX contract**, not a disposable demo. Frontend work must match its dark
  sidebar shell, page headers/actions, cards, tables, forms, empty states and routes. See the
  “Convention: match the mockup” section in `docs/PROJECT.md`.
- Finish by updating the tracker row + the part doc's `Status`, committing, and writing a fresh
  `.handoff.md` (via `/handoff`). Never commit `.handoff.md` or `.env`.

## Commands

- `mise install && mise run dev` — Supabase + Go API + Vite, with hot reload. The runner creates
  `.env`, fills the Supabase publishable key, and rewrites `host.docker.internal` to `127.0.0.1`
  for host processes.
- `mise run check` — the full gate: Go tests + golangci-lint + ESLint + frontend build. There is no
  CI workflow; run this before finishing.
- Focused checks:
  - `cd backend && go test ./internal/api/handler -run TestName -v`
  - `cd backend && golangci-lint run ./...`
  - `cd frontend && bun run lint` / `bun run build` / `bun run format:check`
- `mise run stop` stops Supabase + compose; `mise run db:status` prints local keys;
  `mise tasks` lists everything.

## Environment gotchas

- On Windows/Rancher Desktop, `mise`/`docker` may not be on an agent's PATH. Prefix
  `$env:PATH = "C:\Program Files\Rancher Desktop 2\resources\win32\bin;$HOME\.local\bin;" + $env:PATH`
  or use `mise exec -- <tool>`.
- Supabase on Windows needs `-x studio`; the mise runner already adds it. Studio is unavailable
  there, but Auth/Postgres/Mailpit work.
- Vite runs from `frontend/`, so a raw `bun run dev` does **not** read the root `.env`. Prefer
  `mise run dev`; it injects `VITE_*` and the API proxy target.
- Compose runs `backend` + `frontend` only. Postgres and Auth always come from `supabase start`
  (auth `sub` and `users` must share one database) — do not add a compose Postgres.
- Never put the Supabase service-role/secret key in a `VITE_*` variable; those values are inlined
  into the browser bundle.

## Architecture

- Backend entrypoint: `backend/cmd/server/main.go` (config → store → migrations → auth → router).
  HTTP wiring is `internal/api/router.go`; handlers in `internal/api/handler`; SQL in
  `internal/store`; JWT verification in `internal/auth`.
- Queries are hand-written pgx. `sqlc` is mentioned in `docs/assets/decisions.md` but is **not
  wired** — there is no `sqlc.yaml` or generated code.
- Migrations: add `backend/migrations/NNNNN_name.sql` with goose `-- +goose Up/Down` blocks. They
  are embedded (`migrations/embed.go`) and applied by the API on startup; there is no separate
  migrate command. Do not change schema outside migrations.
- Current schema: `users`, `accounts`, `categories`, `transactions`, `transfers`. Deferred drift:
  `accounts.connection_id` (Part 05) and `accounts.owner_household_id` FK (Part 04).
- The backend is the only DB client (no RLS). Every resource query must be scoped to the
  authenticated user (`owner_type='user'`, `owner_user_id`) and foreign/absent rows must return
  `404`, not leak existence. Use `middleware.UserFrom` in handlers.
- Adding a resource requires: store methods, handler interface + fake-store tests, a **required**
  `RouterConfig` dependency (NewRouter panics if nil), routes, `main.go` wiring, and updated stubs
  in `internal/api/router_test.go`.
- API: `/api/v1`, bearer token, errors `{ "error": { "code", "message" } }`, list responses
  `{ "data": [...], "meta": { limit, offset, total } }`. See `docs/assets/api.md`.
- Money is always integer minor units (cents) with an ISO 4217 currency; credit-card debt is
  negative. Never store or calculate money as float.

## Frontend

- Entry: `src/main.tsx` → `src/app/App.tsx`; protected pages render inside `src/app/AppLayout.tsx`.
  Feature folders live in `src/features/*`; the token-attaching API client and shared types are in
  `src/lib/api.ts`. Use the `@/` alias and existing `src/components/ui` components.
- Frontend work is **not done** until the screen has been opened in `mockup/` and in the app side by
  side; fix visible drift and record intentional deviations in `docs/assets/decisions.md`. Every
  part doc has a **UI parity** checkpoint, and Part 08 audits every route.
- React hooks lint (`react-hooks/set-state-in-effect`) rejects synchronous `setState` in effect
  bodies. Settle state in promise callbacks, as `HomePage` does.
- There is no frontend unit-test runner; `bun run lint` plus `bun run build` (`tsc -b` + Vite) are
  the checks. TypeScript is intentionally pinned to 6.x for `typescript-eslint`; don't bump it.

## Docs

- `docs/assets/database.md` and `docs/assets/api.md` are the schema/API specs; load only the ones
  the active part references.
- Docs must not go stale: if implementation deviates, update the relevant asset **and** add a row
  to `docs/assets/decisions.md`.
