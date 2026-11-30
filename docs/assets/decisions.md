# Decisions & Open Questions

## Decisions

| Decision | Choice | Rationale |
|----------|--------|-----------|
| Language/framework | Go + Gin | chosen by owner |
| DB driver + queries | pgx/v5 + sqlc | type-safe, performant |
| Migrations | goose | SQL, embeddable |
| Auth | Supabase Auth (Google) | chosen over Firebase; single vendor with Postgres |
| Database | Supabase Postgres | relational fits accounts/transactions/reconciliation |
| Frontend | React/Vite/TS + Tailwind + shadcn/ui | chosen by owner |
| Repo | monorepo | single project |
| Deploy | Docker-first | chosen by owner |
| Money | integer minor units | avoid float errors |
| Multi-user | personal + shared household ("both") | chosen by owner |
| Multi-currency | no FX conversion in v1 | chosen by owner |
| Reconciliation | match synced vs. manual | chosen by owner |
| DB access | backend only, no RLS | single service-role client |
| Start | fresh empty repo | old repo is reference only |
| Package manager | bun (not npm/pnpm) | owner preference |
| Toolchain | mise (`mise.toml`: go + bun) | available on owner's machine |

## Open questions

1. **FX stance** — "no conversion" and "use Pluggy's rate" were both selected. Resolved for v1 as
   *no conversion, no stored rates*; if conversion is added later, Pluggy is the rate source.
   Confirm.
2. **Pluggy sandbox credentials** — not yet obtained; blocks part 05. Start the application now.
3. **Supabase hosted vs. local** — early dev can use local Postgres + hosted/local Auth. Decide at
   part 01.
4. **Category enrichment** — auto-map Pluggy categories to user categories? In or out of v1?
5. **Ignore rules** — support pattern/wildcard ignore rules beyond exact transaction id?
6. **UUID v4 vs v7** — v4 chosen for simplicity; v7 (time-ordered) could improve index locality.
   Minor; revisit if list performance matters.
