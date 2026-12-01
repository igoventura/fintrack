# Part 08 — Mockup Parity Audit

> Status: ⬜ not started · Depends on: 07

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
| `#/login` | login | ⬜ | |
| `#/` | dashboard (totals, Upcoming, Recent) | ⬜ | |
| `#/accounts` | accounts list | ⬜ | |
| `#/accounts/new` | account form | ⬜ | |
| `#/accounts/:id` | account detail + transactions | ⬜ | |
| `#/accounts/:id/edit` | account form (edit) | ⬜ | |
| `#/transactions` | filters, Upcoming, paginated table | ⬜ | |
| `#/transactions/new` | transaction form | ⬜ | |
| `#/transactions/:id/edit` | transaction form (edit) | ⬜ | |
| `#/transfers/new` | transfer form | ⬜ | |
| `#/categories` | categories list + inline form | ⬜ | |
| `#/investments` | investments (read-only) | ⬜ | |
| `#/households` | households + members | ⬜ | |
| `#/connect` | connect bank + connections | ⬜ | |
| `#/reconcile` | reconciliation | ⬜ | |
| shell | sidebar, Viewing switcher, user block | ⬜ | |

## Tasks

- [ ] Audit the shared shell: dark sidebar, brand, **Viewing** context switcher, nav order,
      active state, user block (avatar, name/e-mail, sign out).
- [ ] Walk every route above and compare structure, labels, cards, tables, forms, empty/error
      states and action placement with the mockup.
- [ ] Verify the responsive behaviour: on narrow screens the sidebar collapses to the mockup's top
      bar and tables scroll instead of breaking the layout.
- [ ] Verify the flows, not just the screens: create/edit/delete an account, a transaction, a
      transfer and a category; switch the Viewing context; connect/sync; reconcile.
- [ ] Fix every visible difference, keeping changes UI-only where possible.
- [ ] Record intentional deviations in `decisions.md` (mock-only controls, disabled future
      screens, deliberate additions).
- [ ] Run `mise run check`; commit.

## Acceptance criteria

- Every shipped route matches the mockup's layout, labels, states and flows at desktop width.
- The shell matches at desktop width and collapses like the mockup on narrow screens.
- No dead links or enabled controls for unshipped behaviour.
- Every intentional deviation is listed in `assets/decisions.md`.
- `mise run check` is green.
