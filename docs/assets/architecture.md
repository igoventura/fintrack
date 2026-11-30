# Architecture

Reference for stack, layout, flows, authorization, security, and local dev. Load when setting up
the repo, auth, Pluggy, or infrastructure.

## Stack

| Layer | Choice | Notes |
|-------|--------|-------|
| Backend | Go 1.23+ / Gin | JSON REST API |
| DB driver | pgx/v5 | `pgxpool` |
| Query layer | sqlc | typed Go from SQL |
| Migrations | goose | SQL, embeddable |
| Config | env vars | `.env.example` |
| Logging | `log/slog` (JSON) | request id + user id |
| Validation | `go-playground/validator/v10` | |
| IDs | UUID v4 | `gen_random_uuid()` |
| Auth | Supabase Auth (Google) | backend verifies JWT |
| DB | PostgreSQL (Supabase) | |
| Frontend | React 18+ / Vite / TS | Tailwind + shadcn/ui |
| Routing | React Router | |
| Server state | TanStack Query | |
| Forms | React Hook Form + Zod | |
| Client state | Zustand | light (auth, UI) |
| Open finance | Pluggy.ai REST | read-only, Brazil |
| Deploy | Docker-first | docker-compose for dev |
| Package manager | bun | frontend installs/scripts |
| Toolchain | mise | `mise.toml`: go + bun |

## Repo layout

```
fintrack/
  README.md
  docs/                       # PROJECT.md, parts/, assets/
  .env.example
  docker-compose.yml
  backend/
    cmd/server/main.go
    internal/
      api/                    # router, middleware, handlers
        middleware/           # auth, logging, request id, recovery
        handler/              # accounts, transactions, categories, ...
      auth/                   # JWT verify, user provisioning
      accounts/ transactions/ categories/ households/
      reconcile/              # matching engine
      pluggy/                 # Pluggy client + sync
      store/                  # pgx pool, sqlc queries, repositories
    migrations/               # goose SQL
    go.mod
  frontend/
    src/
      app/                    # router, providers
      features/               # accounts, transactions, households, reconcile, ...
      components/ui/          # shadcn/ui
      lib/                    # api client, supabase client
  infra/
    Dockerfile.backend
    Dockerfile.frontend
```

## System diagram

```
 Browser (React SPA)
    │  Google OAuth (Supabase Auth)
    │  Authorization: Bearer <JWT>
    ▼
 Go API (Gin)
    ├── auth middleware (verify Supabase JWT → user)
    ├── accounts / transactions / categories / households / reconcile
    ├── pluggy client ──────────► Pluggy.ai REST (read-only sync)
    │                              ▲ webhooks (item updates)
    └── store (pgx/sqlc) ────────► PostgreSQL (Supabase)
```

- Frontend talks to the Go API only for domain data (never directly to Postgres).
- Frontend talks to Supabase only for auth.
- Backend is the sole gatekeeper to the database.

## Auth flow

1. Frontend: `supabase.auth.signInWithOAuth({ provider: "google" })`.
2. Supabase returns a session (JWT access + refresh token); client stores and refreshes.
3. Frontend sends `Authorization: Bearer <token>` on every API call.
4. Backend middleware verifies the JWT (Supabase project JWT secret, HS256 — or JWKS), extracts
   `sub` and `email`.
5. Backend resolves `sub` → `User`; auto-provisions if missing.
6. Request proceeds with `user` in context.

## Pluggy flow

**Connect:** user clicks "Connect bank" → backend `POST /connect_token` → frontend opens Pluggy
widget → user authenticates → Pluggy returns `itemId` → frontend `POST /api/v1/connections` →
backend stores `Connection` and triggers initial sync.

**Sync (read-only):** fetch accounts (`GET /items/{id}/accounts`) → upsert; for each account
fetch transactions (`GET /accounts/{id}/transactions`, paginated) → upsert → run reconciliation
matching → update `Connection.status`/`last_synced_at`.

**Webhooks:** `POST /api/v1/webhooks/pluggy` (signature-verified) enqueues a sync and returns 200.

**Credentials:** `PLUGGY_CLIENT_ID`, `PLUGGY_CLIENT_SECRET` (env only). Brazil sandbox.

## Authorization model

- Every resource is scoped to an owner (`user_id` or `household_id`).
- Personal: only the owning user.
- Shared: all household members read; write limited by role — `owner`/`admin` full, `member`
  writes transactions on shared accounts but not metadata or membership.

## Security

- Secrets via env; `.env` git-ignored.
- No direct DB access from browser; Postgres network-private.
- RLS not used (backend is sole DB client — see `database.md`).
- Pluggy webhooks verified by signature.
- Parameterized queries only (sqlc).
- Rate limiting / per-user scoping on sync endpoints.

## Local dev (Docker-first)

`docker-compose.yml` services: `postgres`, `backend` (Go API), `frontend` (Vite, proxies `/api`).

Toolchain (Go + bun) is pinned in `mise.toml`; run `mise install` to provision local SDKs.

Early dev can run against local Postgres while Supabase Auth uses a hosted project or
`supabase start` (local Auth). Keep Supabase configurable.

## Observability

Structured JSON logs (`slog`) with `X-Request-Id`, user id, method/path; request logging +
recovery middleware. OpenTelemetry optional/later.
