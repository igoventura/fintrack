# Part 08 — Mockup Parity Audit

> Status: ✅ done · Depends on: 07

## Start (kickoff)

1. Open [`../PROJECT.md`](../PROJECT.md); confirm parts 00–07 are ✅.
2. Read [`../prep/mockup.md`](../prep/mockup.md) and the “Convention: match the mockup” section in
   [`../PROJECT.md`](../PROJECT.md), then open [`../../mockup/index.html`](../../mockup/index.html).
3. Start the stack (`mise run dev`) with enough demo data to exercise every state (accounts,
   transactions, transfers, categories, households, connections, investments, reconciliation).
4. Walk every route in the checklist below at desktop and narrow width, side by side with the
   mockup; fix visible differences and record intentional deviations in
   [`../assets/decisions.md`](../assets/decisions.md).
5. Run `mise run check`; mark ✅ in the tracker + this doc's Status line; commit.

## Goal

Final UI/UX parity pass: the app reproduces the mockup's shell, screens, states, flows and
responsive behaviour, and every remaining difference is intentional and documented.

## Inputs (preconditions)

- Parts 00–07 ✅ — every screen has shipped.
- The mockup is the UI/UX contract, not a disposable demo.

## Outputs (contracts)

- A completed parity checklist (table below) covering every shipped route.
- Fixes for any visible drift between the mockup and the app.
- Intentional deviations recorded in [`../assets/decisions.md`](../assets/decisions.md).
- `mise run check` clean.

## Parity checklist

| Route | Mockup screen | Checked | Notes / deviations |
|-------|---------------|---------|--------------------|
| `#/login` | login | ✅ | Standalone card (no empty sidebar); adds e-mail/password auth alongside Google OAuth (`decisions.md`) |
| `#/` | dashboard (totals, Upcoming, Recent) | ✅ | Enabled `Connect bank` action; adds installment pills on `Upcoming` too; browser-locale currency |
| `#/accounts` | accounts list | ✅ | Green/red balances, `Synced`/`Manual` & `active` pills, institution subline, compact inline delete confirm (`Cancel`/`Confirm`) |
| `#/accounts/new` | account form | ✅ | Adds `← Accounts` link, interactive `Owner` selector (`decisions.md`), hides `Credit limit` unless `credit_card` |
| `#/accounts/:id` | account detail + transactions | ✅ | Adds `← Accounts`, `Delete`, `Account number` card when set, `synced` tx pill, 2-col credit card grid (`decisions.md`) |
| `#/accounts/:id/edit` | account form (edit) | ✅ | Pre-filled edit form with interactive `Owner` selector and `Save changes` |
| `#/transactions` | filters, Upcoming, paginated table | ✅ | 6+1 filter bar, `3/12` installment badge, red `Delete`/`Delete transfer` with compact inline confirm (no `1280×800` overflow) |
| `#/transactions/new` | transaction form | ✅ | Adds `← Transactions` link and inline `transfer` link in type hint |
| `#/transactions/:id/edit` | transaction form (edit) | ✅ | Pre-filled edit form; transfer legs display read-only guard redirecting to list |
| `#/transfers/new` | transfer form | ✅ | Adds `← Transactions` link; same-currency target filtering and atomic two-leg creation |
| `#/categories` | categories list + inline form | ✅ | Adds owner badge per row, owner picker inside inline `Rename`, inline `Delete` confirm (`decisions.md`) |
| `#/investments` | investments (read-only) | ✅ | Summary cards + `Positions` table with type/subtype color pills matching mockup palette |
| `#/households` | households + members | ✅ | Adds caller `role` badge and household `Rename`/`Delete` controls; role selector & direct-add by email |
| `#/connect` | connect bank + connections | ✅ | Quick-connect cards, `amber` syncing pill, inline `Disconnect` confirm, Malvo `widgetUrl` + Item ID fallback (`decisions.md`) |
| `#/reconcile` | reconciliation | ✅ | All 4 sections (`Suggestions`, `Unmatched`, `Matched`, `Ignored`); `Match` disabled until candidate picked (`decisions.md`) |
| shell | sidebar, Viewing switcher, user block | ✅ | `#0f172a` sidebar, `Viewing` switcher, 8 nav links, user block without mock-only `Reset`; wraps cleanly at `390px` |

## Tasks

- [x] Audit the shared shell: dark sidebar, brand, **Viewing** context switcher, nav order,
      active state, user block (avatar, name/e-mail, sign out).
- [x] Walk every route above and compare structure, labels, cards, tables, forms, empty/error
      states and action placement with the mockup.
- [x] Verify the responsive behaviour: on narrow screens the sidebar collapses to the mockup's top
      bar and tables scroll instead of breaking the layout.
- [x] Verify the flows, not just the screens: create/edit/delete an account, a transaction, a
      transfer and a category; switch the Viewing context; connect/sync; reconcile.
- [x] Fix every visible difference, keeping changes UI-only where possible.
- [x] Record intentional deviations in `decisions.md` (mock-only controls, disabled future
      screens, deliberate additions).
- [x] Run `mise run check`; commit.

## Acceptance criteria

- Every shipped route matches the mockup's layout, labels, states and flows at desktop width.
- The shell matches at desktop width and collapses like the mockup on narrow screens.
- No dead links or enabled controls for unshipped behaviour.
- Every intentional deviation is listed in `assets/decisions.md`.
- `mise run check` is green.
