# Part 00 — Scaffold & Tooling

> Status: ⬜ not started

## Goal

A runnable, dockerized monorepo skeleton with a health-checked backend and frontend.

## Context (read these)

- [`../assets/architecture.md`](../assets/architecture.md) — stack, repo layout, local dev.
- [`../assets/decisions.md`](../assets/decisions.md) — repo & tooling decisions.

## Tasks

- [ ] Initialize monorepo: `.gitignore`, `.editorconfig`, `README.md`, `docs/` in place.
- [ ] Backend: `go mod init`, Gin server with `GET /health`, `log/slog` JSON logging, env config
      loader, graceful shutdown, `infra/Dockerfile.backend`.
- [ ] Frontend: Vite + React + TypeScript scaffold; Tailwind + shadcn/ui initialized;
      `infra/Dockerfile.frontend`; dev proxy `/api` → backend.
- [ ] Infra: `docker-compose.yml` (postgres + backend + frontend), `.env.example`.
- [ ] Backend `golangci-lint`; frontend ESLint + Prettier.
- [ ] Verify `docs/PROJECT.md` quickstart instructions are accurate.

## Acceptance criteria

- `docker compose up --build` brings up postgres, backend, frontend.
- `GET /health` returns 200.
- Vite app renders and proxies a `/api` request to the backend.
