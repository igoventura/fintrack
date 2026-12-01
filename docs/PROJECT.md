# Fintrack — Project Overview & Tracker

Lean description + status tracker. For detailed reference, load only the docs a task needs
(see "How to work").

## What it is

Personal finance tracker. Users connect banks/credit cards via **Pluggy.ai** (read-only),
manage accounts and transactions, view **investments** (read-only), and **reconcile** synced vs.
manually entered transactions. Supports personal accounts and accounts **shared** with a
household, in **multiple currencies** (no FX conversion in v1).

## Stack (summary)

| Layer | Choice |
|-------|--------|
| Backend | Go (Gin) + pgx/sqlc + goose |
| Database | PostgreSQL (Supabase) |
| Auth | Supabase Auth (Google OAuth) |
| Frontend | React + Vite + TypeScript + Tailwind + shadcn/ui |
| Open finance | Pluggy.ai (read-only, Brazil) |
| Deploy | Docker-first |
| Package manager | bun |
| Toolchain | mise (`mise.toml`) |

## Quickstart

```bash
mise install                 # Go + bun (versions pinned in mise.toml)
cp .env.example .env         # fill in Supabase/Pluggy values as parts need them
docker compose up --build    # postgres + backend + frontend
```

- Frontend: <http://localhost:5173> (Vite proxies `/api` to the backend).
- Backend: <http://localhost:8080/health> (also exposed at `/api/health`).

## How to work on this project

Design comes first, then implementation part by part. Each session loads **one part doc** plus
only the assets it references — never the whole repo.

1. **Upfront:** build the mocked interface — [`prep/mockup.md`](prep/mockup.md) — to settle
   screens, flows, and the API contract before writing real code.
2. Open the part doc (`parts/<NN>-<name>.md`) and follow its **Start (kickoff)** block.
3. Read the **Context** assets it links (only those).
4. Verify the **Inputs** (preconditions) exist; implement the tasks; satisfy the **Outputs**
   (contracts).
5. Verify acceptance criteria, then mark the part done (tracker + Status line).

## Session handoff

Wrap up each session with `/handoff` — it writes an **uncommitted** `.handoff.md`
(git-ignored) capturing progress, drift, and next steps. Start the next session with
`/resume` to pick up where you left off.

## Tracker

| Phase | Doc | Status |
|-------|-----|--------|
| Prep — Mocked interface | [prep/mockup.md](prep/mockup.md) | ✅ done |
| Part 00 — Scaffold & tooling | [parts/00-scaffold.md](parts/00-scaffold.md) | ⬜ not started |
| Part 01 — Authentication | [parts/01-auth.md](parts/01-auth.md) | ⬜ not started |
| Part 02 — Accounts CRUD | [parts/02-accounts.md](parts/02-accounts.md) | ⬜ not started |
| Part 03 — Transactions CRUD | [parts/03-transactions.md](parts/03-transactions.md) | ⬜ not started |
| Part 04 — Households & sharing | [parts/04-households.md](parts/04-households.md) | ⬜ not started |
| Part 05 — Pluggy sync | [parts/05-pluggy.md](parts/05-pluggy.md) | ⬜ not started (blocked: Pluggy app) |
| Part 06 — Reconciliation | [parts/06-reconciliation.md](parts/06-reconciliation.md) | ⬜ not started |
| Part 07 — Hardening & polish | [parts/07-hardening.md](parts/07-hardening.md) | ⬜ not started |

Status legend: ⬜ not started · 🔵 in progress · ✅ done.

## Convention: keep the tracker updated

When a part is worked on or completed, update **both**:

1. Its row in the tracker table above (`⬜` → `🔵` → `✅`).
2. The `Status` line at the top of its doc in `parts/`.

## Session kickoff (canonical)

This block is repeated at the top of every part doc so a fresh session always starts the same way:

1. Open [`PROJECT.md`](PROJECT.md) and confirm prior parts are ✅ in the tracker.
2. Read the **Context** assets linked in this part doc (only those).
3. `git checkout main && git pull`; verify the **Inputs** (preconditions) actually exist.
4. Implement the tasks; keep changes within this part's scope.
5. Mark the part ✅ in the tracker and in this doc's Status line; commit.

## Drift convention

Docs must not go stale. If implementation deviates from an asset (schema, API shape, matching
rules, stack choice), update the relevant asset **and** add a note to
[`assets/decisions.md`](assets/decisions.md) explaining the change.

## Open items

See [`assets/decisions.md`](assets/decisions.md) for the full list and rationale. Summary:

1. **Pluggy app** — create one to get `CLIENT_ID`/`CLIENT_SECRET` (blocks part 05; sandbox
   connectors are automatic).
2. **FX stance** — v1 does no conversion and stores no rates; Pluggy is the rate source if added.
3. **Supabase** — hosted project vs. local (`supabase start`) for early dev; verify JWTs via JWKS.
4. **Category enrichment** — map Pluggy categories via `categories.pluggy_category`; deferred.
5. **Ignore rules** — exact transaction id only in v1; patterns deferred.
6. **UUID v4 vs. v7** — v4 in v1; revisit if index locality matters.

Decided in the feature review: credit-card `creditData` on accounts, installment metadata on
transactions, `status='scheduled'` for upcoming rows, explicit `/transfers` endpoints, direct-add
household members by email, and connection traceability (`connection_id` + disconnect).

## Document structure

- `prep/` — preparation steps run before implementation:
  - [`mockup.md`](prep/mockup.md) — build the mocked interface (HTML/CSS/vanilla JS).
- `parts/` — one lean doc per buildable part (goal, kickoff, inputs/outputs, tasks, acceptance).
- `assets/` — detailed reference loaded on demand:
  - [`domain-model.md`](assets/domain-model.md) — entities, ownership, money rules.
  - [`architecture.md`](assets/architecture.md) — stack, layout, auth & Pluggy flows, security.
  - [`database.md`](assets/database.md) — full schema.
  - [`api.md`](assets/api.md) — API conventions, endpoint sketch, resource shapes.
  - [`reconciliation.md`](assets/reconciliation.md) — matching engine rules.
  - [`decisions.md`](assets/decisions.md) — decisions & open questions.
