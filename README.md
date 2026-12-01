# Fintrack

Personal finance tracker for accounts, credit cards and transactions, with bank sync behind a
provider adapter ([Pluggy.ai](https://pluggy.ai) in v1) and reconciliation between synced and
manually entered transactions. Personal and shared-household scopes, multiple currencies, no FX
conversion in v1.

> **Status:** Part 02 of 07 — authentication and personal account/credit-card CRUD are done.
> Households, open-finance sync, reconciliation and hardening are next. The full tracker lives in
> [`docs/PROJECT.md`](docs/PROJECT.md).

## What works today

- **Authentication** — Supabase Auth with Google OAuth and an e-mail/password path for local
  development. The Go API verifies Supabase JWTs via JWKS and auto-provisions the local user.
- **Accounts** — personal checking/savings/cash/investment/credit-card accounts: list, create,
  edit and soft-delete; credit limits and masked account numbers; a read-only credit-card panel for
  provider-synced data.
- **API** — Gin + pgx, embedded goose migrations applied on startup, caller-scoped resources and a
  consistent JSON error envelope.

## Stack

| Layer | Choice |
|-------|--------|
| Backend | Go + Gin + pgx + goose |
| Database | PostgreSQL (Supabase) |
| Auth | Supabase Auth (Google OAuth + e-mail/password in dev) |
| Frontend | React + Vite + TypeScript + Tailwind + shadcn/ui |
| Open finance | Provider adapter (`openfinance.Provider`); Pluggy adapter in v1 (read-only) |
| Deploy | Docker-first |
| Toolchain | mise (Go, bun, Supabase CLI, golangci-lint) |

## Quickstart

Requirements: [mise](https://mise.jdx.dev) and Docker (Rancher Desktop 2 on Windows).

```bash
mise install
mise run dev
```

That is the whole setup. On the first run `mise run dev`:

1. creates `.env` from `.env.example`;
2. starts local Supabase (Postgres + Auth);
3. fills `VITE_SUPABASE_PUBLISHABLE_KEY` from `supabase status`;
4. starts the Go API and the Vite dev server with hot reload.

Open <http://localhost:5173> and use **Create one** to make a local e-mail/password account. The
e-mail path is enabled for development; Google sign-in works once OAuth credentials are added (see
[Configuration](#configuration)).

| Service | URL |
|---------|-----|
| Frontend | <http://localhost:5173> |
| API health | <http://localhost:8080/health> (also `/api/health`) |
| Supabase API / Auth | <http://127.0.0.1:54321> |
| Postgres | `127.0.0.1:54322` |
| Mailpit (caught e-mails) | <http://127.0.0.1:54324> |

Press `Ctrl+C` to stop the API and Vite; Supabase keeps running. `mise run stop` stops Supabase and
any compose services too.

### Run with Docker instead

```bash
mise run dev:docker
```

This builds the backend + frontend images and runs them through `docker compose`. Supabase still
comes from the CLI so auth and app data share one database. The compose frontend runs Vite in dev
mode without source bind mounts — rerun the task after code changes.

## Commands

| Command | What it does |
|---------|--------------|
| `mise run dev` | Supabase + Go API + Vite (host-native, hot reload) |
| `mise run dev:docker` | Supabase + `docker compose up --build` |
| `mise run stop` | Stop compose services and local Supabase |
| `mise run backend` | Only the Go API (starts Supabase first) |
| `mise run frontend` | Only the Vite dev server (starts Supabase first) |
| `mise run db:start` / `db:stop` | Start / stop local Supabase |
| `mise run db:status` | Show local Supabase URLs and keys |
| `mise run env:init` | Create `.env` and fill the Supabase publishable key |
| `mise run test` | Backend Go tests |
| `mise run lint` | `golangci-lint` + ESLint |
| `mise run build` | Type-check and build the frontend |
| `mise run check` | Tests + linters + frontend build |
| `mise run format` | `go fmt` + Prettier |

## Configuration

All local settings live in `.env` at the repo root (git-ignored). `mise run dev` creates it on the
first run; `mise run env:init` recreates/fills it explicitly.

| Variable | Purpose |
|----------|---------|
| `DATABASE_URL` | Postgres connection string. `mise run dev` rewrites the Docker hostname to `127.0.0.1` for host processes; compose uses `host.docker.internal`. |
| `SUPABASE_URL` | Backend → Supabase URL (JWKS). Same host rewrite applies. |
| `SUPABASE_JWT_ISSUER` | Token `iss` claim, normally `http://127.0.0.1:54321/auth/v1`. |
| `SUPABASE_JWT_AUDIENCE` | Expected `aud` claim (`authenticated`). |
| `VITE_SUPABASE_URL` | Supabase URL used by the browser. |
| `VITE_SUPABASE_PUBLISHABLE_KEY` | Publishable (anon) key, safe for the browser. Filled automatically from `supabase status`. |
| `SUPABASE_AUTH_EXTERNAL_GOOGLE_CLIENT_ID` / `_SECRET` | Optional Google OAuth client. Redirect URI: `http://127.0.0.1:54321/auth/v1/callback`. Restart Supabase after changing them. |
| `PLUGGY_CLIENT_ID` / `_SECRET` | Reserved for the Part 05 open-finance adapter. |

Never put the Supabase service-role/secret key in a `VITE_*` variable — those values are inlined
into the browser bundle.

## How it fits together

```text
browser ──/api/*──> Vite proxy ──> Go API (Gin) ──pgx──> Supabase Postgres
   │                                  │
   └──────── auth token ──────────────┘
              Supabase Auth (JWT via JWKS)
```

- The backend is the only database client; authorization is enforced in the application layer (no
  RLS). Every account query is scoped to the authenticated user.
- Migrations are embedded in the binary and applied on startup, so a fresh database self-migrates.
- Money is stored as integer minor units (cents) with an explicit ISO 4217 currency; scheduled
  transactions never contribute to balances.
- The browser only calls `/api/*`; Vite (and the deploy reverse proxy) forwards it to the backend.

## Project layout

| Path | What |
|------|------|
| `backend/` | Go API — handlers, stores, JWT verification, embedded migrations |
| `frontend/` | React app — features, shadcn/ui components, typed API client |
| `scripts/` | Cross-platform dev runner used by the mise tasks |
| `infra/` | `Dockerfile.backend`, `Dockerfile.frontend` |
| `supabase/` | Local Supabase project config (`config.jsonc`) |
| `docs/` | Tracker, part docs and on-demand reference assets |
| `mockup/` | Static UX prototype — the UI/API contract |
| `mise.toml` | Pinned tools + all local tasks |

Run individual tools directly if you prefer: `go run ./cmd/server` in `backend/`, `bun run dev` in
`frontend/` (with the env vars from `.env`). The mise tasks wire the environment for you.

## Windows + Rancher Desktop 2

The RD2 VM cannot mount Supabase Studio's Windows-side snippets bind, so the tasks start Supabase
with `-x studio` on Windows. Auth, Postgres and Mailpit still work; Studio is unavailable. On macOS,
Linux or Docker Desktop, `supabase start` includes Studio normally. See
[`docs/assets/architecture.md`](docs/assets/architecture.md) → Local dev for details.

## Documentation

- [`docs/PROJECT.md`](docs/PROJECT.md) — project overview and build tracker.
- [`docs/parts/`](docs/parts/) — one lean doc per buildable part.
- [`docs/assets/`](docs/assets/) — domain model, database schema, API contract, architecture,
  reconciliation rules and decisions.
- [`docs/prep/mockup.md`](docs/prep/mockup.md) — how the mocked interface was built.
