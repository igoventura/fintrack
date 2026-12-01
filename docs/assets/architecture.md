# Architecture

Reference for stack, layout, flows, authorization, security, and local dev. Load when setting up
the repo, auth, open finance, or infrastructure.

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
| Open finance | `openfinance.Provider` port + **Malvo** adapter (v1) | read-only, Brazil; provider swappable |
| Deploy | Docker-first | docker-compose for dev |
| Package manager | bun | frontend installs/scripts |
| Toolchain | mise | `mise.toml`: go + bun + supabase + golangci-lint |
| Lint / format | golangci-lint (backend) · ESLint + Prettier (frontend) | see `backend/.golangci.yml`, `frontend/eslint.config.js` |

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
      openfinance/            # provider-agnostic port + sync orchestration
        malvo/                # Malvo adapter (v1)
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
  supabase/
    config.jsonc              # local Supabase project (Postgres + Auth)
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
    ├── openfinance (port + sync) ──► malvo adapter ──► Malvo REST (read-only)
    │                                                      ▲ webhooks (item updates)
    └── store (pgx/sqlc) ────────► PostgreSQL (Supabase)
```

- Frontend talks to the Go API only for domain data (never directly to Postgres).
- Frontend talks to Supabase only for auth.
- Backend is the sole gatekeeper to the database.

## Auth flow

1. Frontend: `supabase.auth.signInWithOAuth({ provider: "google" })`.
2. Supabase returns a session (JWT access + refresh token); client stores and refreshes.
3. Frontend sends `Authorization: Bearer <token>` on every API call.
4. Backend middleware verifies the JWT via Supabase **JWKS** (keys fetched lazily, cached 15 min,
   and refetched when an unknown `kid` appears; issuer/audience checked); the legacy HS256
   project secret is a fallback. Extracts `sub`, `email` and the display name from the token.
5. Backend resolves `sub` → `User`; auto-provisions (upserts) the row if missing.
6. Request proceeds with `user` in context; the access log includes `user_id`.

## Open finance flow (provider adapter)

`openfinance.Provider` is the port the rest of the backend depends on: create a connect token, get
an item, list accounts/transactions/investments for an item, delete an item, and parse/verify
webhooks. The **Malvo adapter** (`internal/openfinance/malvo`) implements it; Malvo JSON shapes,
item statuses, `creditData` and `creditCardMetadata` never leave the adapter. Sync orchestration,
idempotent upserts and reconciliation stay provider-neutral, so changing providers means writing
one new adapter.

**Connect:** user clicks "Connect bank" → backend asks the adapter for a short-lived connect token
(Malvo: exchange `MALVO_CLIENT_ID`+`MALVO_CLIENT_SECRET` for an `apiKey` at
`POST https://api.malvo.io/auth`, valid 2h, then `POST /connect_token` with `X-API-KEY`, valid
30min) → frontend opens the provider widget (`https://malvo.io/connect?token=...`) → user
authenticates → the widget returns an item id → frontend `POST /api/v1/connections` (itemId +
destination `ownerType`/`ownerId`) → backend stores the `Connection` and triggers an initial sync.

The connection belongs to the connecting user; imported accounts and investments inherit the chosen
destination owner (personal or a household the user belongs to). `DELETE /connections/:id`
disconnects the item (revoking at the provider best-effort) and stops future syncs while keeping
imported data.

**Sync (read-only):** the adapter lists accounts (Malvo: `GET /accounts?itemId=…`) → upsert
(including credit-card fields from `creditData` and `connection_id`); for each account list
transactions (Malvo: `GET /v2/transactions?accountId=…`, cursor-paginated) → upsert (including
installment fields from `creditCardMetadata`, and future-dated rows → `status=scheduled`); list
investments (Malvo: `GET /investments?itemId=…`) → upsert (with `connection_id`); then update
`Connection.status`/`last_synced_at`. Scheduled transactions are excluded from reconciliation until
they post.

- **Amounts:** the provider returns signed decimal amounts in the account currency; the adapter
  converts to minor units at the boundary (`round(amount × 100)`, 2-decimal currencies only in v1
  — see `decisions.md`) and normalizes credit-card signs (Malvo credit-card purchases/debt are
  positive upstream, negated to negative in Fintrack). Investments carry `quantity` (decimal) plus
  `amount`/`balance` (minor units).
- **Investments** are read-only in v1 (no manual CRUD); they are scoped by owner
  (`user`/`household`) like accounts and categories.
- **Item status:** a connection is not necessarily ready when the widget closes. The adapter maps
  provider statuses (`WAITING_USER_INPUT`, `LOGIN_ERROR`, `OUTDATED`, `UPDATING`, `UPDATED`, …) to
  `Connection.status` (`connected`/`syncing`/`error`/`disconnected`).

**Webhooks:** `POST /api/v1/webhooks/malvo` (HMAC-SHA256 `Malvo-Signature` verified by the adapter)
triggers a sync for the matching connection and returns 200. A new provider adds its own webhook
route under `/api/v1/webhooks/<provider>`.

**Credentials:** `MALVO_CLIENT_ID`, `MALVO_CLIENT_SECRET`, `MALVO_WEBHOOK_SECRET` (env only).
When credentials are unset, the API boots cleanly; `OPENFINANCE_PROVIDER=mock` can be used for
local end-to-end UI testing before configuring live Malvo Sandbox credentials.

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

`supabase start` provides Postgres + Auth. `docker-compose.yml` runs only `backend` (Go API) and
`frontend` (Vite, proxies `/api`) — no compose Postgres, because the `users` mirror and the auth
`sub` must live in the same database.

```bash
mise install                 # provision Go + bun + Supabase CLI + golangci-lint
supabase start               # Postgres 54322, API 54321, Studio 54323
supabase status              # copy the keys into .env
cp .env.example .env
docker compose up --build
# frontend: http://localhost:5173
# backend:  http://localhost:8080/health
```

The Supabase project config lives in `supabase/config.jsonc` (committed), so `supabase start`
works from a clean clone. The Vite dev server proxies `/api` to the backend service, so the
browser calls `/api/health` (alias of `/health`). Toolchain (Go + bun + Supabase CLI +
golangci-lint) is pinned in `mise.toml`; run `mise install` to provision local SDKs.

Part 01 made persistence and auth mandatory: the backend needs `DATABASE_URL` and `SUPABASE_URL`,
runs the embedded goose migrations on startup, and verifies tokens against the project JWKS.
Supabase tokens name the **public** issuer (`http://127.0.0.1:54321/auth/v1`), so inside Docker the
compose file sets `SUPABASE_JWT_ISSUER` while `SUPABASE_URL` (JWKS fetch) stays on
`host.docker.internal`. Google OAuth needs a client id/secret (redirect URI
`http://127.0.0.1:54321/auth/v1/callback`) in `.env`; without it, sign in with the e-mail/password
form kept enabled for local dev.

Checks:

```bash
cd backend  && mise exec -- golangci-lint run ./... && go test ./...
cd frontend && bun run lint && bun run format:check && bun run build
```

The compose frontend image runs the Vite dev server (`target: dev`) with the source baked in; there
are no source bind mounts, so rebuild (`docker compose up --build`) to pick up frontend changes.

Docker comes from Rancher Desktop; its daemon must be running before `supabase start` or
`docker compose`. For deploy, point the same env vars at a hosted Supabase project (JWKS
verification is unchanged).

> **Windows + Rancher Desktop 2:** run `supabase start -x studio`. RD2's VM only maps
> `/mnt/<drive>` paths, and the CLI passes Studio's `supabase/snippets` bind as a Windows path,
> which the daemon rejects. Auth, Postgres and Mailpit are unaffected; inspect the DB with
> `docker exec -it supabase_db_fintrack psql -U postgres`. Docker Desktop (or running the CLI
> inside WSL) supports the full stack including Studio.

## Observability

Structured JSON logs (`slog`) with `X-Request-Id`, user id, method/path; request logging +
recovery middleware. OpenTelemetry optional/later.
