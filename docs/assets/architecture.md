# Architecture

Reference for stack, layout, flows, authorization, security, and local dev. Load when setting up
the repo, auth, Pluggy, or infrastructure.

## Stack

| Layer | Choice | Notes |
|-------|--------|-------|
| Backend | Go 1.27 / Gin | JSON REST API |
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
4. Backend middleware verifies the JWT via Supabase **JWKS** (cached keys, issuer/audience
   checked); the legacy HS256 project secret is a fallback. Extracts `sub` and `email`.
5. Backend resolves `sub` → `User`; auto-provisions if missing.
6. Request proceeds with `user` in context.

## Pluggy flow

**Connect:** user clicks "Connect bank" → backend exchanges `CLIENT_ID`+`CLIENT_SECRET` for an
`apiKey` (`POST https://api.pluggy.ai/auth`, valid 2h) and mints a short-lived connect token
(`POST https://api.pluggy.ai/connect_token` with `X-API-KEY`, valid 30min) → frontend opens the
Pluggy Connect widget with that `accessToken` → user authenticates → the widget's `onSuccess`
returns an `itemId` → frontend `POST /api/v1/connections` (itemId + destination
`ownerType`/`ownerId`) → backend stores the `Connection` and triggers an initial sync.

The connection belongs to the connecting user; imported accounts and investments inherit the chosen
destination owner (personal or a household the user belongs to). `DELETE /connections/:id`
disconnects the item and stops future syncs while keeping imported data.

**Sync (read-only):** fetch accounts (`GET https://api.pluggy.ai/accounts?itemId=…`) → upsert
(including `creditData` → credit-card fields and `connection_id`); for each account fetch
transactions (`GET https://api.pluggy.ai/transactions?accountId=…`, paginated) → upsert
(including `creditCardMetadata` → installment fields, and future-dated rows → `status=scheduled`);
fetch investments (`GET https://api.pluggy.ai/investments?itemId=…`) → upsert (with `connection_id`);
then run reconciliation matching → update `Connection.status`/`last_synced_at`. Scheduled
transactions are excluded from reconciliation until they post.

- **Amounts:** Pluggy returns signed decimal amounts in the account currency; convert to minor
  units at the boundary (`round(amount × 100)`, 2-decimal currencies only in v1 — see
  `decisions.md`). Investments carry `quantity` (decimal) plus `amount`/`balance` (minor units).
- **Investments** are read-only in v1 (no manual CRUD); they are scoped by owner
  (`user`/`household`) like accounts and categories.
- **Item status:** a connection is not necessarily ready when the widget closes. Handle Pluggy item
  status/execution (e.g. `WAITING_USER_INPUT`, `ACCOUNT_NEEDS_ACTION`, `INVALID_CREDENTIALS`,
  `PARTIAL_SUCCESS`) and map to `Connection.status` (`connected`/`syncing`/`error`/`disconnected`).

**Webhooks:** `POST /api/v1/webhooks/pluggy` (signature-verified) enqueues a sync and returns 200.

**Credentials:** `PLUGGY_CLIENT_ID`, `PLUGGY_CLIENT_SECRET` (env only). New apps start with
Sandbox connectors (fake institutions; test creds `user-ok`/`password-ok`, MFA `123456`) — no
live credentials needed to develop.

## Authorization model

- Every resource is scoped to an owner (`user_id` or `household_id`).
- Personal: only the owning user.
- Shared: all household members read; writes are limited by role.

| Action | owner | admin | member |
|--------|:-----:|:-----:|:------:|
| Read shared accounts/transactions/categories/investments | ✅ | ✅ | ✅ |
| Create/edit/delete transactions on shared accounts | ✅ | ✅ | ✅ |
| Create/edit/delete shared accounts and categories | ✅ | ✅ | ❌ |
| Manage membership / household metadata | ✅ | ✅ | ❌ |
| Delete household / transfer ownership | ✅ | ❌ | ❌ |

Transactions carry `created_by` for audit; members may edit any transaction on a shared account
(household trust model), while account/category metadata stays owner/admin-only.

## Security

- Secrets via env; `.env` git-ignored.
- No direct DB access from browser; Postgres network-private.
- RLS not used (backend is sole DB client — see `database.md`).
- Pluggy webhooks verified by signature.
- Parameterized queries only (sqlc).
- Rate limiting / per-user scoping on sync endpoints.

## Local dev (Docker-first)

`docker-compose.yml` services: `postgres`, `backend` (Go API), `frontend` (Vite, proxies `/api`).

```bash
mise install                 # provision Go + bun
cp .env.example .env
docker compose up --build
# frontend: http://localhost:5173
# backend:  http://localhost:8080/health
```

The Vite dev server proxies `/api` to the backend service, so the browser calls `/api/health`
(alias of `/health`). Toolchain (Go + bun) is pinned in `mise.toml`; run `mise install` to provision
local SDKs.

Early dev can run against local Postgres while Supabase Auth uses a hosted project or
`supabase start` (local Auth). Keep Supabase configurable.

## Observability

Structured JSON logs (`slog`) with `X-Request-Id`, user id, method/path; request logging +
recovery middleware. OpenTelemetry optional/later.
