# Frontend

React + Vite + TypeScript + Tailwind CSS v4 + shadcn/ui.

```bash
bun install
bun run dev          # http://localhost:5173, proxies /api to the backend
bun run lint         # ESLint (flat config)
bun run format       # Prettier
bun run build        # tsc -b && vite build
```

The dev server proxies `/api/*` to `VITE_BACKEND_ORIGIN` (default `http://localhost:8080`; docker
compose sets `http://backend:8080`).

Layout:

- `src/app/` — application shell; router and providers arrive with Part 01.
- `src/components/ui/` — shadcn/ui components (`bunx shadcn@latest add <name>`).
- `src/lib/` — API client (`api.ts`, error envelope from `docs/assets/api.md`) and helpers.

TypeScript is pinned to 6.x: `typescript-eslint` does not support the 7.x native port yet (see
`docs/assets/decisions.md`).
