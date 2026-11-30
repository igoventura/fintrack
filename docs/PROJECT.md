# Fintrack — Project Overview & Tracker

Lean description + status tracker. For detailed reference, load only the docs a task needs
(see "How to work").

## What it is

Personal finance tracker. Users connect banks/credit cards via **Pluggy.ai** (read-only),
manage accounts and transactions, and **reconcile** synced vs. manually entered transactions.
Supports personal accounts and accounts **shared** with a household, in **multiple currencies**
(no FX conversion in v1).

## Stack (summary)

| Layer | Choice |
|-------|--------|
| Backend | Go (Gin) + pgx/sqlc + goose |
| Database | PostgreSQL (Supabase) |
| Auth | Supabase Auth (Google OAuth) |
| Frontend | React + Vite + TypeScript + Tailwind + shadcn/ui |
| Open finance | Pluggy.ai (read-only, Brazil) |
| Deploy | Docker-first |

## How to work on this project

Each session loads **one part doc** from [`parts/`](parts/) plus only the assets it references.
Do not load the whole repo.

1. Open `parts/<NN>-<name>.md`.
2. Read the "Context" section and open only those `assets/` links.
3. Implement the tasks, verify the acceptance criteria, then mark the part done in the tracker below.

## Tracker

| Part | Doc | Status |
|------|-----|--------|
| 00 — Scaffold & tooling | [parts/00-scaffold.md](parts/00-scaffold.md) | ⬜ not started |
| 01 — Authentication | [parts/01-auth.md](parts/01-auth.md) | ⬜ not started |
| 02 — Accounts CRUD | [parts/02-accounts.md](parts/02-accounts.md) | ⬜ not started |
| 03 — Transactions CRUD | [parts/03-transactions.md](parts/03-transactions.md) | ⬜ not started |
| 04 — Households & sharing | [parts/04-households.md](parts/04-households.md) | ⬜ not started |
| 05 — Pluggy sync | [parts/05-pluggy.md](parts/05-pluggy.md) | ⬜ not started (blocked: sandbox creds) |
| 06 — Reconciliation | [parts/06-reconciliation.md](parts/06-reconciliation.md) | ⬜ not started |
| 07 — Hardening & polish | [parts/07-hardening.md](parts/07-hardening.md) | ⬜ not started |

Status legend: ⬜ not started · 🔵 in progress · ✅ done.

## Convention: keep the tracker updated

When a part is worked on or completed, update **both**:

1. Its row in the tracker table above (`⬜` → `🔵` → `✅`).
2. The `Status` line at the top of its doc in `parts/`.

This keeps the tracker the single source of truth so any session can see progress at a glance.

## Open items

See [`assets/decisions.md`](assets/decisions.md). Quick list:

1. Pluggy sandbox credentials not yet obtained (blocks part 05).
2. Confirm FX stance: no conversion in v1; Pluggy is the rate source if added later.
3. Supabase hosted vs. local (`supabase start`) for early dev.

## Document structure

- `parts/` — one lean doc per buildable part (goal, context, tasks, acceptance criteria).
- `assets/` — detailed reference loaded on demand:
  - [`domain-model.md`](assets/domain-model.md) — entities, ownership, money rules.
  - [`architecture.md`](assets/architecture.md) — stack, layout, auth & Pluggy flows, security.
  - [`database.md`](assets/database.md) — full schema.
  - [`api.md`](assets/api.md) — API conventions & endpoint sketch.
  - [`reconciliation.md`](assets/reconciliation.md) — matching engine rules.
  - [`decisions.md`](assets/decisions.md) — decisions & open questions.
