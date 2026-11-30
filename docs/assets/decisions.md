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
| Pluggy amounts | convert decimal → minor units at sync boundary | Pluggy returns signed decimals (`-55.9`, `8500`, `21544.6`); we store `bigint` minor units, so sync multiplies by 100 and rounds (2-decimal currencies only in v1) |
| Investments | read-only from Pluggy (v1) | Pluggy returns investments (funds/ETF/fixed income/equity/pension); display positions only, no manual buy/sell in v1; `type`/`subtype` stored as Pluggy-native text |
| Tenant switcher | "Viewing" selector (Personal vs each household) scopes every screen | owner chose fully separated spaces; accounts/transactions/categories/investments are filtered by the selected owner (personal = user, shared = household) |

## Open questions

1. **FX stance** — "no conversion" and "use Pluggy's rate" were both selected. Resolved for v1 as
   *no conversion, no stored rates*; if conversion is added later, Pluggy is the rate source.
   Confirm.
2. **Pluggy sandbox** — new apps get **sandbox connectors automatically** (no special credentials to
   obtain). Requires creating a Pluggy app on the dashboard to get `CLIENT_ID`/`CLIENT_SECRET`
   (secret shown once). Sandbox test creds: username `user-ok`, password `password-ok`, MFA
   `123456`; `user-*` variants simulate every error/edge status. Blocks part 05 only until an app
   is created.
3. **Supabase hosted vs. local** — early dev can use local Postgres + hosted/local Auth. Decide at
   part 01.
4. **Category enrichment** — Pluggy transactions already carry `category` (name) + `categoryId`
   (numeric string). Map these to user/household categories via `categories.pluggy_category`
   (schema already has the column). Open: in/out of v1.
5. **Ignore rules** — support pattern/wildcard ignore rules beyond exact transaction id?
6. **UUID v4 vs v7** — v4 chosen for simplicity; v7 (time-ordered) could improve index locality.
   Minor; revisit if list performance matters.
7. **Credit cards** — model is currently `type=credit_card` + `credit_limit`. Pluggy `creditData`
   also carries brand, level, due dates (`balanceDueDate`), `availableCreditLimit`, `minimumPayment`.
   Capture these? To review next session.
8. **Installments** — Pluggy returns `creditCardMetadata` (`installmentNumber`, `totalInstallments`,
   `totalAmount`, `billId`). Current model treats each installment as a separate transaction; no
   grouping/linking. Add an installment link? To review next session.
9. **Future transactions** — `status` has `pending`, but scheduled/future-dated transactions
   (upcoming bills) aren't modeled. Add a scheduled/future concept? To review next session.
