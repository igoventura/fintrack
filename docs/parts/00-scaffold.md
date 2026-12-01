# Part 00 — Scaffold & Tooling

> Status: ⬜ not started · Depends on: — (fresh repo)

## Start (kickoff)

1. Open [`../PROJECT.md`](../PROJECT.md); confirm prior parts are ✅.
2. Read the **Context** assets below (only those).
3. `git checkout main && git pull`; verify the **Inputs** exist.
4. Implement the tasks; keep within this part's scope.
5. Mark ✅ in the tracker + this doc's Status line; commit.

## Goal

A runnable, dockerized monorepo skeleton with a health-checked backend and frontend.

## Inputs (preconditions)

- Clean repo on `main` (docs present).
- Docker installed and running — **Rancher Desktop** on this machine (`docker` CLI at
  `C:\Program Files\Rancher Desktop 2\resources\win32\bin`, compose plugin in
  `~/.docker/cli-plugins`). Verify with `docker version` / `docker compose version`.
- `mise` available — toolchain (go + bun + supabase) is pinned in `mise.toml`; run `mise install`.

## Outputs (contracts)

- `docker-compose.yml` with `backend` + `frontend` (Postgres/Auth come from `supabase start`, not
  compose).
- `GET /health` → `200`.
- Vite app with `/api` proxy to the backend.
- `.env.example` (local Supabase URL/keys + `DATABASE_URL` placeholders), backend `golangci-lint`,
  frontend ESLint + Prettier.

## Context (read these)

- [`../assets/architecture.md`](../assets/architecture.md) — stack, repo layout, local dev.
- [`../assets/decisions.md`](../assets/decisions.md) — repo & tooling decisions.

## Tasks

- [ ] Initialize monorepo: `.gitignore`, `.editorconfig`, `.gitattributes` (LF), `docs/` in place.
- [ ] Backend: `go mod init`, Gin server with `GET /health`, `log/slog` JSON logging, env config
      loader, graceful shutdown, `infra/Dockerfile.backend`.
- [ ] Frontend: `bun create vite` scaffold (React + TS); Tailwind + shadcn/ui initialized
      (via `bunx`); `infra/Dockerfile.frontend`; dev proxy `/api` → backend.
- [ ] Infra: `docker-compose.yml` (backend + frontend), `.env.example` (Supabase local keys,
      `DATABASE_URL` → `host.docker.internal:54322`).
- [ ] Backend `golangci-lint`; frontend ESLint + Prettier.
- [ ] Verify `docs/PROJECT.md` quickstart instructions are accurate.

## Acceptance criteria

- `docker compose up --build` brings up backend + frontend (`supabase start` supplies Postgres).
- `GET /health` returns 200.
- Vite app renders and proxies a `/api` request to the backend.
