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
| Tenant scope API | list endpoints accept `ownerType` (`user`/`household`) + `ownerId`; every list returns `{ data, meta }` | matches the mockup's `{ ownerType, ownerId }` scope and keeps filtering server-side |
| Credit cards | capture Pluggy `creditData` as read-only fields on `accounts` (brand, level, limit, available limit, due/close dates, minimum payment); no bills table in v1; debt stored negative | cheap nullable columns; makes the card screen useful without modelling statements yet |
| Installments | store Pluggy `creditCardMetadata` on each transaction (number, total, total amount, bill id, optional group id); each installment stays a transaction; UI shows `3/12`; no separate table | matches Pluggy's per-installment transactions and enables grouping later |
| Scheduled transactions | add `status = scheduled` + `posted_at`; `date` is the scheduled date; exclude scheduled rows from balances, spend totals, and reconciliation | upcoming bills stay visible without polluting current totals; recurrence rules are out of scope |
| Transfers | explicit `POST/DELETE /api/v1/transfers`; same currency only; atomic two-sided write; excluded from reconciliation except exact external id | gives transfers a clear contract and prevents double-counting |
| Household membership | direct-add an existing user by email in v1 (no invitation email/accept flow) | no email infrastructure needed; invitations can be added later |
| Delete semantics | account soft-delete cascades its transactions; category delete nulls `category_id` on transactions; household delete is blocked while shared accounts exist | predictable, auditable data integrity |
| Soft-delete indexes | partial unique indexes include `deleted_at IS NULL` | re-syncing after a soft delete must not collide with the old row |
| Connections | `connection_id` on accounts + investments; `DELETE /api/v1/connections/:id` disconnects (keeps data); owner (personal/household) chosen at connect | traceability, clean disconnect, and explicit sharing destination |
| JWT verification | verify via Supabase JWKS (cached) with issuer/audience; HS256 secret as fallback | Supabase now issues asymmetric signing keys by default |
| Reconciliation matching | `suggested` always has a manual candidate; auto-match only when exactly one candidate; ignore is reversible | fewer false auto-matches; users can undo an ignore |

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
   part 01; JWT verification should support JWKS either way.
4. **Category enrichment** — Pluggy transactions already carry `category` (name) + `categoryId`
   (numeric string). Map these to user/household categories via `categories.pluggy_category`
   (schema already has the column). Open: in/out of v1.
5. **Ignore rules** — support pattern/wildcard ignore rules beyond exact transaction id? Exact id
   only in v1; add patterns later.
6. **UUID v4 vs v7** — v4 chosen for simplicity; v7 (time-ordered) could improve index locality.
   Minor; revisit if list performance matters.

## Deferred to post-v1

- Credit-card bills/statements (`billId`, due dates, per-bill totals) as first-class entities.
- Recurring/scheduled transaction rules (v1 only stores a single scheduled row).
- Household invitation emails / accept flow (v1 direct-adds by email).
- Category enrichment from Pluggy categories.
- Pattern/wildcard reconciliation ignore rules.
- FX conversion and stored rates.
- UUID v7.
