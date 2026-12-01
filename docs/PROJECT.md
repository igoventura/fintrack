# Fintrack — Project Overview & Tracker

Lean description + status tracker. For detailed reference, load only the docs a task needs
(see "How to work").

## What it is

Personal finance tracker. Users connect banks/credit cards through a provider-agnostic adapter
(**Pluggy.ai** in v1, read-only), manage accounts and transactions, view **investments**
(read-only), and **reconcile** synced vs. manually entered transactions. Supports personal
accounts and accounts **shared** with a household, in **multiple currencies** (no FX conversion in
v1).

## Stack (summary)

| Layer | Choice |
|-------|--------|
| Backend | Go (Gin) + pgx/sqlc + goose |
| Database | PostgreSQL (Supabase) |
| Auth | Supabase Auth (Google OAuth) |
| Frontend | React + Vite + TypeScript + Tailwind + shadcn/ui |
| Open finance | Provider adapter (`openfinance.Provider`); **Pluggy** adapter in v1 (read-only, Brazil) |
| Deploy | Docker-first |
| Package manager | bun |
| Toolchain | mise (`mise.toml`: go + bun + supabase + golangci-lint) |

## Quickstart

```bash
mise install                 # Go + bun + Supabase CLI + golangci-lint (pinned in mise.toml)
mise run dev                 # Supabase + Go API + Vite (host-native, hot reload)
# or: mise run dev:docker    # Supabase + docker compose (backend + frontend images)
```

- `mise run dev` creates/fills `.env` on the first run, starts local Supabase, then the Go API and
  Vite. `Ctrl+C` stops the app; `mise run stop` also stops Supabase. `mise tasks` lists all tasks
  (tests, lint, build, db helpers).
- Frontend: <http://localhost:5173> (Vite proxies `/api` to the backend).
- Backend: <http://localhost:8080/health> (also exposed at `/api/health`).
- Supabase local: API <http://127.0.0.1:54321>, Postgres `127.0.0.1:54322`, Studio
  <http://127.0.0.1:54323>. `mise run db:status` prints the keys for `.env`.
- **Windows + Rancher Desktop 2:** the mise tasks add `-x studio` automatically (the RD2 VM cannot
  map the Studio snippets bind). Auth/Postgres/Mailpit still work; Studio is unavailable. Details in
  [`assets/architecture.md`](assets/architecture.md) → Local dev.

## How to work on this project

Design comes first, then implementation part by part. Each session loads **one part doc** plus
only the assets it references — never the whole repo.

1. **Upfront:** build the mocked interface — [`prep/mockup.md`](prep/mockup.md) — to settle
   screens, flows, and the API contract before writing real code.
2. Open the part doc (`parts/<NN>-<name>.md`) and follow its **Start (kickoff)** block.
3. Read the **Context** assets it links (only those).
4. Verify the **Inputs** (preconditions) exist; implement the tasks, matching the mockup screens
   and flows; satisfy the **Outputs** (contracts).
5. Verify acceptance criteria, then mark the part done (tracker + Status line). Every part doc has
   a **UI parity** checkpoint for its screens; Part 08 is the final audit of every route.

## Session handoff

Wrap up each session with `/handoff` — it writes an **uncommitted** `.handoff.md`
(git-ignored) capturing progress, drift, and next steps. Start the next session with
`/resume` to pick up where you left off.

## Tracker

| Phase | Doc | Status |
|-------|-----|--------|
| Prep — Mocked interface | [prep/mockup.md](prep/mockup.md) | ✅ done |
| Part 00 — Scaffold & tooling | [parts/00-scaffold.md](parts/00-scaffold.md) | ✅ done |
| Part 01 — Authentication | [parts/01-auth.md](parts/01-auth.md) | ✅ done |
| Part 02 — Accounts CRUD | [parts/02-accounts.md](parts/02-accounts.md) | ✅ done |
| Part 03 — Transactions CRUD | [parts/03-transactions.md](parts/03-transactions.md) | ✅ done |
| Part 04 — Households & sharing | [parts/04-households.md](parts/04-households.md) | ⬜ not started |
| Part 05 — Open finance sync | [parts/05-pluggy.md](parts/05-pluggy.md) | ⬜ not started (deferred: Pluggy app at kickoff) |
| Part 06 — Reconciliation | [parts/06-reconciliation.md](parts/06-reconciliation.md) | ⬜ not started |
| Part 07 — Hardening & polish | [parts/07-hardening.md](parts/07-hardening.md) | ⬜ not started |
| Part 08 — Mockup parity audit | [parts/08-mockup-audit.md](parts/08-mockup-audit.md) | ⬜ not started |

Status legend: ⬜ not started · 🔵 in progress · ✅ done.

## Convention: keep the tracker updated

When a part is worked on or completed, update **both**:

1. Its row in the tracker table above (`⬜` → `🔵` → `✅`).
2. The `Status` line at the top of its doc in `parts/`.

## Convention: match the mockup

[`mockup/`](../mockup/index.html) is the **UI/UX contract**, not just an API sketch. Frontend work
must reproduce the corresponding screen:

- the shared shell: dark left sidebar with brand, **Viewing** context switcher, vertical nav and the
  user block (avatar, name/e-mail, sign out);
- page structure: header + muted subtitle, page actions row, stat cards, cards, table wrappers,
  empty/error states and forms;
- the mockup's routes, labels and flows, including the responsive behavior (the sidebar collapses
  to a top bar on narrow screens).

Before marking a UI task done, open the mockup and the implementation side by side and fix visible
differences. If a deviation is intentional (for example a screen that ships in a later part), record
it in [`assets/decisions.md`](assets/decisions.md).

Each part doc repeats this as a **UI parity (mockup screens)** checkpoint; Part 08
([`parts/08-mockup-audit.md`](parts/08-mockup-audit.md)) is the final audit of every shipped route.

## Session kickoff (canonical)

This block is repeated at the top of every part doc so a fresh session always starts the same way:

1. Open [`PROJECT.md`](PROJECT.md) and confirm prior parts are ✅ in the tracker.
2. Read the **Context** assets linked in this part doc (only those), then open the matching
   screen(s) in [`mockup/`](../mockup/index.html).
3. `git checkout main && git pull`; verify the **Inputs** (preconditions) actually exist.
4. Implement the tasks; match the mockup's layout and flows; keep changes within this part's scope.
5. Mark the part ✅ in the tracker and in this doc's Status line; commit.

## Drift convention

Docs must not go stale. If implementation deviates from an asset (schema, API shape, matching
rules, stack choice), update the relevant asset **and** add a note to
[`assets/decisions.md`](assets/decisions.md) explaining the change.

## Open items

See [`assets/decisions.md`](assets/decisions.md) for the full list and rationale. Two items are
still open:

1. **Pluggy app** — create it at the Part 05 kickoff to get `CLIENT_ID`/`CLIENT_SECRET` (sandbox
   connectors are automatic). Deferred; nothing before Part 05 depends on it.
2. **Google OAuth client** — create it in Google Cloud (redirect
   `http://127.0.0.1:54321/auth/v1/callback`) and add the id/secret to `.env`; the config is
   committed with `env()` references, so the stack boots without it and e-mail/password covers the
   local JWT path.

Resolved on 2026-11-30: local Supabase (`supabase start`) for dev Auth + Postgres (Docker via
Rancher Desktop; compose runs `backend` + `frontend` only); open finance behind an
`openfinance.Provider` adapter with Pluggy as the v1 implementation; no FX conversion or stored
rates in v1; category enrichment out of v1; exact-transaction-id reversible ignores; UUID v4;
`mise.toml` keeps Go + bun and adds the Supabase CLI.

Decided in the feature review: credit-card `creditData` on accounts, installment metadata on
transactions, `status='scheduled'` for upcoming rows, explicit `/transfers` endpoints, direct-add
household members by email, and connection traceability (`connection_id` + disconnect).

## Document structure

- `prep/` — preparation steps run before implementation:
  - [`mockup.md`](prep/mockup.md) — build the mocked interface (HTML/CSS/vanilla JS).
- `parts/` — one lean doc per buildable part (goal, kickoff, inputs/outputs, tasks, acceptance).
- `assets/` — detailed reference loaded on demand:
  - [`domain-model.md`](assets/domain-model.md) — entities, ownership, money rules.
  - [`architecture.md`](assets/architecture.md) — stack, layout, auth & open-finance flows, security.
  - [`database.md`](assets/database.md) — full schema.
  - [`api.md`](assets/api.md) — API conventions, endpoint sketch, resource shapes.
  - [`reconciliation.md`](assets/reconciliation.md) — matching engine rules.
  - [`decisions.md`](assets/decisions.md) — decisions & open questions.
