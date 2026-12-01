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
| Toolchain | mise (`mise.toml`: go + bun + supabase) | available on owner's machine; Supabase CLI is provisioned by mise |
| Local DB + Auth | `supabase start` (Supabase CLI) for dev; hosted project later | one Postgres for both Auth and app data; no split-brain between auth and `users` |
| Dev containers | Docker via Rancher Desktop; compose runs `backend` + `frontend` only | Supabase CLI owns Postgres/Auth; a second compose Postgres would duplicate the database |
| Open finance | provider-agnostic `openfinance.Provider` port; **Malvo** adapter in v1 (switched from Pluggy at Part 05 kickoff) | provider may change; domain code and sync orchestration must not import provider types. External keys are provider-neutral (`external_account_id`, `external_item_id`, `external_id`, `external_bill_id`); `source` is `manual`/`synced`/`system`; `connections.provider` records which adapter owns the item. Malvo (`https://docs.malvo.io/`) matches our connect-token, `creditData`, `creditCardMetadata`, investments, and HMAC webhook model |
| Provider amounts | convert decimal → minor units at sync boundary; normalize credit-card signs | Open Finance Brazil providers (Malvo) return signed decimals for bank accounts and positive purchase amounts / positive debt balances for credit cards; the adapter converts to `bigint` minor units (`round(amount × 100)`) and negates credit-card balances/purchases so debt and outflows are always negative in Fintrack |
| Connections owner & connect-token (Part 05) | `connections` stores `provider`, `owner_type`, `owner_user_id`, `owner_household_id`; add `POST /api/v1/connections/connect-token` and `POST /api/v1/webhooks/malvo` | preserves the chosen destination space across re-syncs and matches the mockup's Owner column on `#/connect`; connect-token endpoint keeps widget URL/token generation behind the adapter |
| Investments | read-only from Pluggy (v1) | Pluggy returns investments (funds/ETF/fixed income/equity/pension); display positions only, no manual buy/sell in v1; `type`/`subtype` stored as Pluggy-native text |
| Tenant switcher | "Viewing" selector (Personal vs each household) scopes every screen | owner chose fully separated spaces; accounts/transactions/categories/investments are filtered by the selected owner (personal = user, shared = household) |
| Tenant scope API | list endpoints accept `ownerType` (`user`/`household`) + `ownerId`; every list returns `{ data, meta }` | matches the mockup's `{ ownerType, ownerId }` scope and keeps filtering server-side |
| Credit cards | capture Pluggy `creditData` as read-only fields on `accounts` (brand, level, limit, available limit, due/close dates, minimum payment); no bills table in v1; debt stored negative | cheap nullable columns; makes the card screen useful without modelling statements yet |
| Installments | store Pluggy `creditCardMetadata` on each transaction (number, total, total amount, bill id, optional group id); each installment stays a transaction; UI shows `3/12`; no separate table | matches Pluggy's per-installment transactions and enables grouping later |
| Scheduled transactions | add `status = scheduled` + `posted_at`; `date` is the scheduled date; exclude scheduled rows from balances, spend totals, and reconciliation | upcoming bills stay visible without polluting current totals; recurrence rules are out of scope |
| Transfers | explicit `POST/DELETE /api/v1/transfers`; same currency only; atomic two-sided write; excluded from reconciliation except exact external id | gives transfers a clear contract and prevents double-counting |
| Transfer link exposure | transaction responses include a derived read-only `transferId`; no `GET /transfers` in v1; `DELETE /transfers/:id` removes both legs | the UI can delete a pair from the transactions table without an extra list endpoint; keeps the endpoint sketch small |
| Transfer leg edits | direct `PATCH /transactions/:id` on a transfer leg returns `409`; pairs are managed through `/transfers` | preserves the two-sided invariant and the same-currency rule |
| Scheduled list default | `GET /transactions` excludes `scheduled` unless `status=scheduled` or `includeScheduled=true` | Upcoming rows stay visible without polluting the main ledger/balances, matching the mockup |
| Account delete cascade (Part 03) | with `transactions` present, account soft-delete also soft-deletes its transactions, both legs of any touching transfer, and hard-deletes the link rows | completes the Part 02 deferral without dangling transfer links |
| Household membership | direct-add an existing user by email in v1 (no invitation email/accept flow) | no email infrastructure needed; invitations can be added later |
| Household endpoints & shapes (Part 04) | expose `GET/PATCH/DELETE /households/:id`, `GET/PATCH /households/:id/members`, caller `role` on `Household`, and embedded `user` on `Membership` | completes households CRUD and matches the mockup's member table without extra user-lookup endpoints |
| Household authorization 403 vs 404 (Part 04) | foreign personal resources return `404`; shared household resources and household routes return `403` to non-members and unauthorized roles | keeps personal rows non-enumerable while satisfying the Part 04 contract that non-members get `403` on shared accounts |
| Household FK cascade (Part 04) | `accounts.owner_household_id` and `categories.owner_household_id` use `ON DELETE CASCADE`; `DELETE /households/:id` checks active shared accounts and returns `409` | mirrors `owner_user_id` so deleting an empty household succeeds even after previously shared accounts were soft-deleted |
| Ownership selection UI (Part 04) | Account Form and Category edit expose an `Owner` selector (Personal vs manageable households), and Account Detail / Category rows display owner badges | satisfies the Part 04 ownership-toggle task; extends the mockup's static `Owner:` hint on the account form |
| Delete semantics | account soft-delete cascades its transactions; category delete nulls `category_id` on transactions; household delete is blocked while shared accounts exist | predictable, auditable data integrity |
| Accounts `connection_id` timing | omitted from the Part 02 `accounts` table; Part 05 adds it via `ALTER TABLE` | `connections` does not exist yet; follows `database.md` and the Part 02 kickoff drift note |
| Account delete cascade timing | Part 02 soft-deletes the account only; the transaction cascade lands with the `transactions` table in Part 03 | the table does not exist in Part 02, so the cascade cannot be referenced without a fake FK |
| Account household FK timing | `accounts.owner_household_id` is a plain uuid in Part 02; Part 04 adds the FK when `households` exists | owner columns are part of the Part 02 contract, but households arrive in Part 04 |
| Soft-delete indexes | partial unique indexes include `deleted_at IS NULL` | re-syncing after a soft delete must not collide with the old row |
| Connections | `connection_id` on accounts + investments; `DELETE /api/v1/connections/:id` disconnects (keeps data); owner (personal/household) chosen at connect | traceability, clean disconnect, and explicit sharing destination |
| JWT verification | verify via Supabase JWKS (cached) with issuer/audience; HS256 secret as fallback | Supabase now issues asymmetric signing keys by default |
| JWKS verifier | `internal/auth`: `golang-jwt/jwt/v5` + lazy JWKS fetch (15m cache, refetch on unknown `kid`); RSA/EC keys, HS256 fallback | avoids a blocking JWKS fetch at boot and survives key rotation |
| JWT issuer config | `SUPABASE_JWT_ISSUER` is separate from `SUPABASE_URL` | the backend reaches Supabase at `host.docker.internal` in Docker, but tokens name the public `127.0.0.1` issuer |
| Migrations at startup | embedded goose FS (`backend/migrations`) applied by the API on boot | a container migrates itself; no extra tooling or bind mounts |
| User provisioning | upsert `users` on every authenticated request (`supabase_id` = JWT `sub`) | first request creates the row; later requests refresh `email`/`display_name` |
| Dev sign-in | login page offers e-mail/password alongside Google; confirmations stay off locally | Google credentials are optional to boot and to exercise the JWT path |
| Reconciliation matching | `suggested` always has a manual candidate; auto-match only when exactly one candidate; ignore is reversible | fewer false auto-matches; users can undo an ignore |
| Reconciliation list & deduping (Part 06) | expose `GET /reconcile/matches?status=…` with embedded `manual`/`synced` transactions; `ListTransactions` excludes `synced` rows that have a `matched` row | matches the mockup's Matched & Ignored sections without N+1 lookups, and guarantees matched manual+synced pairs never double-count in the ledger |
| Frontend tooling | ESLint 10 (flat config) + Prettier; TypeScript pinned to 6.x | `typescript-eslint` does not support the TS 7 native port yet, so the scaffold's TS 7 pin was lowered; ESLint owns correctness, Prettier owns formatting |
| Backend tooling | golangci-lint v2 via mise; config in `backend/.golangci.yml` | one lint entry point; gofmt/goimports run as formatters |
| Compose frontend | Vite dev server inside the image (`target: dev`), no source bind mounts | keeps `docker compose up --build` self-contained and reproducible; rebuild to pick up changes (HMR mounts deferred) |
| Local Supabase project | `supabase/config.jsonc` committed (`project_id: fintrack`) | the quickstart works from a clean clone; auth provider settings land in Part 01 |
| Hardening & observability (Part 07) | exact `json.Number` + `math/big.Rat` minor-unit rounding in Malvo adapter; unified `INTERNAL` error code & `response.List` nil-slice normalization; request-scoped `slog` logger via `logging.WithLogger`/`FromContext` with sanitized `X-Request-Id`; `00007_query_indexes.sql` (`transactions_account_active_date_idx`, `reconciliation_matches_manual_idx`); GitHub Actions CI with Postgres 17 service container | eliminates IEEE-754 rounding errors (e.g. `1.005`), guarantees consistent API envelopes, ensures every log carries `request_id`/`user_id`, accelerates hot transaction/reconciliation queries, and gates every push/PR |
| Mockup parity audit deviations (Part 08) | intentional UX/auth/feature deviations kept in the React app vs. `mockup/`: standalone `/login` with e-mail/password + Google OAuth (no empty sidebar); `AppLayout` omits mock-only `Reset` button; inline confirmation controls (`Cancel`/`Confirm`/`Disconnect`) instead of `window.confirm`/`prompt`; `AccountFormPage` hides `Credit limit` unless `type === 'credit_card'` and adds `←` back links + interactive `Owner` picker; `AccountDetailPage` adds `← Accounts`, `Delete`, `Account number` card when present, `synced` row pill, and 2-column credit card grid; `HouseholdsPage` adds caller `role` badge and `Rename`/`Delete`; `ConnectPage` adds Malvo `widgetUrl` + manual Item ID form; `ReconcilePage` disables `Match` until a candidate is picked; `money.ts` uses browser locale via `Intl.NumberFormat(undefined, ...)` | preserves real Supabase Auth, accessible non-blocking inline confirmations, Part 04/05 domain capabilities, and standard browser-locale currency formatting |
| Connect page single provider card (post-v1) | `/connect` (app + mockup) shows one **"Connect to &lt;provider&gt;"** card instead of per-bank cards; label comes from new `GET /api/v1/connections/provider` (`{ "provider": "malvo" \| "mock" }`, UI maps `mock` → "Demo provider"); the finish form drops the "Institution" input and `POST /connections` is sent without `institutionName` | the bank is chosen inside the provider widget, so per-bank cards were misleading; the institution name is filled from the provider item (`connector.name`) on the initial sync |
| Period navigator + chip filters (post-v1) | `/transactions` and `/accounts/:id` (app + mockup) replace the From/To + select filter card with a centered period navigator (`‹ Month YYYY ›`) defaulting to the current period plus a rounded chip bar (`Origin`, `Type`, `Status`, `Categories`, `Tags`, toggleable `🔍` search) persisted in URL search params; both pass `includeScheduled=true` so future periods show scheduled rows; credit-card accounts add a user-editable `statement_close_day` (1–31, pre-filled on sync from `balance_close_date`) and browse by statement period (`prevClose+1..close`, clamped to month length, falling back to calendar months when unset); `GET /transactions` gains `accountIds`/`categoryIds`/`tags` CSV filters and `GET /transactions/tags` lists distinct in-scope tags | matches the target UX with fast month/statement browsing and multi-select filtering without introducing a full statements table yet (partially supersedes the v1 "no statements" note) |

## Open questions

1. **Pluggy app** — create one on the dashboard to get `CLIENT_ID`/`CLIENT_SECRET` (secret shown
   once). Deferred to the Part 05 kickoff; nothing else blocks it. Sandbox connectors are
   automatic once an app exists (test creds `user-ok`/`password-ok`, MFA `123456`; `user-*`
   variants simulate error/edge statuses).
2. **Google OAuth client** — create it in the Google Cloud console (OAuth client, authorized
   redirect URI `http://127.0.0.1:54321/auth/v1/callback`) and put the id/secret in `.env` as
   `SUPABASE_AUTH_EXTERNAL_GOOGLE_CLIENT_ID`/`_SECRET`. `supabase/config.jsonc` already references
   them via `env()`; the local stack boots without them, but a real Google round-trip cannot be
   exercised. E-mail/password sign-in covers the JWT path meanwhile.

## Resolved (2026-11-30)

| Question | Resolution |
|----------|------------|
| FX stance | No conversion and no stored rates in v1. If conversion is added later, Pluggy is the rate source. |
| Supabase hosted vs. local | **Local `supabase start`** for dev (Auth + Postgres). Hosted project for deploy. JWT verification uses JWKS either way. |
| Local DB topology | Supabase CLI provides Postgres (port 54322); `docker-compose.yml` runs only `backend` + `frontend`. No second compose Postgres — auth `sub` and `users` must live in the same database. |
| Category enrichment | **Out of v1.** `categories.external_category` stays in the schema for later. |
| Ignore rules | **Exact transaction id only**, reversible (`ignore`/`unignore`). Pattern rules deferred. |
| UUID version | **v4** (`gen_random_uuid()`). |
| Open finance provider | **Adapter pattern**: `openfinance.Provider` port in the domain layer, Pluggy adapter in v1. Provider types stay inside the adapter. App creation deferred to Part 05. |
| Toolchain | Keep `mise.toml`; add the Supabase CLI to it (`mise install` provisions Go + bun + supabase). |
| Docker | Rancher Desktop, daemon verified running; Docker CLI is `C:\Program Files\Rancher Desktop 2\resources\win32\bin\docker.exe` (on PATH; compose plugin copied to `~/.docker/cli-plugins`). |
| Local Supabase on Windows | Use `supabase start -x studio` with Rancher Desktop 2: the VM only maps `/mnt/<drive>`, so Studio's `supabase/snippets` bind (a Windows path) is rejected. Auth + Postgres + Mailpit work; DB access via `docker exec`. Full stack (Studio) works with Docker Desktop or the CLI inside WSL. |

## Deferred to post-v1

- Credit-card bills/statements (`billId`, due dates, per-bill totals) as first-class entities.
- Recurring/scheduled transaction rules (v1 only stores a single scheduled row).
- Household invitation emails / accept flow (v1 direct-adds by email).
- Category enrichment from Pluggy categories.
- Pattern/wildcard reconciliation ignore rules.
- FX conversion and stored rates.
- UUID v7.
