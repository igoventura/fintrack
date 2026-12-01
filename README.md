# Fintrack

Personal finance tracker with bank sync behind a provider adapter ([Pluggy.ai](https://pluggy.ai) in
v1) and account reconciliation. Multi-user (personal + shared household accounts), multi-currency
(native currency per account, no FX conversion in v1).

> **Status:** Part 00 (scaffold & tooling) done — backend + frontend run in Docker. Features land
> part by part; see the tracker in [`docs/PROJECT.md`](docs/PROJECT.md).

## Quickstart

Requirements: Docker (Rancher Desktop on Windows) and [`mise`](https://mise.jdx.dev).

```bash
mise install                 # Go, bun, Supabase CLI, golangci-lint (pinned in mise.toml)
supabase start -x studio     # local Postgres + Auth (Windows/RD2; drop -x studio elsewhere)
cp .env.example .env         # copy keys from `supabase status`
docker compose up --build    # backend + frontend
```

- Frontend: <http://localhost:5173> — Vite proxies `/api` to the backend.
- Backend health: <http://localhost:8080/health> (also exposed at `/api/health`).

Windows + Rancher Desktop 2 cannot mount Supabase Studio's snippets bind, so `-x studio` is used
locally; Auth, Postgres and Mailpit still run. See
[`docs/assets/architecture.md`](docs/assets/architecture.md) → Local dev.

## Layout

| Path | What |
|------|------|
| `backend/` | Go (Gin) API — `go run ./cmd/server`, `go test ./...`, `golangci-lint run ./...` |
| `frontend/` | React + Vite + TS + Tailwind + shadcn/ui — `bun run dev`, `bun run lint`, `bun run build` |
| `infra/` | `Dockerfile.backend`, `Dockerfile.frontend` |
| `supabase/` | Local Supabase project config (`config.jsonc`) |
| `docs/` | Project tracker, part docs, reference assets |
| `mockup/` | Static UX prototype — the UI/API contract |

**Start here:** [`docs/PROJECT.md`](docs/PROJECT.md) — project description + build tracker.
