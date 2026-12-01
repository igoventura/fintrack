# Part 00 — Scaffold & Tooling

> Status: ✅ done · Depends on: — (fresh repo)

## Start (kickoff)

1. Open [`../PROJECT.md`](../PROJECT.md); confirm prior parts are ✅.
2. Read the **Context** assets below (only those), then open the matching screen(s) in
   [`../../mockup/index.html`](../../mockup/index.html).
3. `git checkout main && git pull`; verify the **Inputs** exist.
4. Implement the tasks; match the mockup's layout and flows; keep within this part's scope.
5. Mark ✅ in the tracker + this doc's Status line; commit.

## Goal

A runnable, dockerized monorepo skeleton with a health-checked backend and frontend.

## Inputs (preconditions)

- Clean repo on `main` (docs present).
- Docker installed and running — **Rancher Desktop** on this machine (`docker` CLI at
  `C:\Program Files\Rancher Desktop 2\resources\win32\bin`, compose plugin in
  `~/.docker/cli-plugins`). Verify with `docker version` / `docker compose version`.
- `mise` available — toolchain (go + bun + supabase + golangci-lint) is pinned in `mise.toml`; run
  `mise install`.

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

- [x] Initialize monorepo: `.gitignore`, `.editorconfig`, `.gitattributes` (LF), `docs/` in place.
- [x] Backend: `go mod init`, Gin server with `GET /health`, `log/slog` JSON logging, env config
      loader, graceful shutdown, `infra/Dockerfile.backend`.
- [x] Frontend: `bun create vite` scaffold (React + TS); Tailwind + shadcn/ui initialized
      (via `bunx`); `infra/Dockerfile.frontend`; dev proxy `/api` → backend.
- [x] Infra: `docker-compose.yml` (backend + frontend), `.env.example` (Supabase local keys,
      `DATABASE_URL` → `host.docker.internal:54322`).
- [x] Backend `golangci-lint`; frontend ESLint + Prettier.
- [x] Verify `docs/PROJECT.md` quickstart instructions are accurate.

## Acceptance criteria

- `docker compose up --build` brings up backend + frontend (`supabase start` supplies Postgres).
- `GET /health` returns 200.
- Vite app renders and proxies a `/api` request to the backend.

## Result (verified)

- `docker compose up --build`: backend healthy (`GET /health` → 200 JSON) and frontend served on
  5173; the React page renders, calls `/api/health` through the Vite proxy and shows the health
  card; unknown routes return the `{ "error": { "code", "message" } }` envelope.
- `go test ./...` + `golangci-lint run ./...` clean; `bun run lint`, `bun run format:check` and
  `bun run build` clean.
- `supabase init` committed `supabase/config.jsonc` (`project_id: fintrack`); `supabase start -x
  studio` boots Postgres/Auth, and `DATABASE_URL` from a container via `host.docker.internal:54322`
  connects.
- Notes: TypeScript is pinned to 6.x because typescript-eslint does not support the 7.x native port
  yet; the compose frontend runs the Vite dev server with no source bind mounts (rebuild to pick up
  changes). Both recorded in [`../assets/decisions.md`](../assets/decisions.md).
