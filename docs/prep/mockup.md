# Prep — Mocked Interface (design-first prototype)

> Status: ✅ done

Generate a **clickable static prototype in plain HTML/CSS/vanilla JS** that covers *every*
feature. No build step, no framework, no dependencies — just open it in a browser and click
through. Refine the UX here while change is cheap, then use it as the **UI spec + API contract**
for the real React app and Go backend.

## What you get

A `mockup/` folder at the repo root:

```
mockup/
  index.html        # single page: sidebar + hash-routed screens
  css/styles.css    # all styling (plain CSS)
  js/data.js        # mock data + a small "store" (this is the backend contract)
  js/app.js         # hash router + screen rendering + interactions
```

## Why vanilla

Fastest possible iteration: no toolchain, no install — edit and refresh. The prototype is a
**reference/spec, not the final code**. The real product stays React/Vite/TS
(see `docs/assets/architecture.md`); this mockup only pins down screens, flows, and the API
shape.

## Prereqs

A browser. A static server is optional:

```bash
cd mockup
python -m http.server 8000     # or: npx serve, or just open index.html
```

---

## Step 1 — Create the skeleton

**`mockup/index.html`**

```html
<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>Fintrack — mock</title>
  <link rel="stylesheet" href="css/styles.css" />
</head>
<body>
  <aside id="sidebar"></aside>
  <main id="app"></main>
  <script src="js/data.js"></script>
  <script src="js/app.js"></script>
</body>
</html>
```

## Step 2 — Data model & fixtures (`js/data.js`)

Plain JS objects that **mirror `docs/assets/database.md` and `docs/assets/domain-model.md`**.
Keep field names identical to the DB columns so the real API maps 1:1. Money is always integer
minor units (cents); negative = outflow.

```js
// ---- seed fixtures (cover every feature) ----
const seed = {
  user: { id: 'u1', email: 'igo@example.com', displayName: 'Igo' },
  household: { id: 'h1', name: 'Casa' },
  memberships: [
    { householdId: 'h1', userId: 'u1', role: 'owner' },
    { householdId: 'h1', userId: 'u2', role: 'member' },
  ],
  accounts: [
    { id: 'a1', name: 'Checking', type: 'checking', currency: 'BRL', institution: 'Nubank',
      ownerType: 'user', ownerUserId: 'u1', source: 'pluggy', pluggyAccountId: 'pa1',
      balance: 125000, status: 'active' },
    { id: 'a2', name: 'Credit Card', type: 'credit_card', currency: 'BRL', institution: 'Nubank',
      ownerType: 'user', ownerUserId: 'u1', source: 'manual', creditLimit: 500000,
      balance: -80000, status: 'active' },
    { id: 'a3', name: 'Joint Savings', type: 'savings', currency: 'BRL',
      ownerType: 'household', ownerHouseholdId: 'h1', source: 'manual', balance: 300000,
      status: 'active' },
  ],
  categories: [
    { id: 'c1', name: 'Salary', ownerType: 'user', ownerUserId: 'u1' },
    { id: 'c2', name: 'Groceries', ownerType: 'household', ownerHouseholdId: 'h1' },
    { id: 'c3', name: 'Transport', ownerType: 'user', ownerUserId: 'u1' },
  ],
  transactions: [
    { id: 't1', accountId: 'a1', amount: 500000, currency: 'BRL', date: '2026-11-28',
      description: 'Salary', categoryId: 'c1', type: 'income', status: 'posted', source: 'manual' },
    { id: 't2', accountId: 'a2', amount: -12000, currency: 'BRL', date: '2026-11-27',
      description: 'Supermarket', categoryId: 'c2', type: 'expense', status: 'posted',
      source: 'pluggy', externalId: 'px1' },
    { id: 't3', accountId: 'a3', amount: -4500, currency: 'BRL', date: '2026-11-26',
      description: 'Bus pass', categoryId: 'c3', type: 'expense', status: 'posted',
      source: 'pluggy', externalId: 'px2' },
  ],
  connections: [
    { id: 'conn1', pluggyItemId: 'item1', institutionName: 'Nubank', status: 'connected',
      lastSyncedAt: '2026-11-29T10:00:00Z' },
  ],
  matches: [
    { id: 'm1', manualTransactionId: 't9', syncedTransactionId: 't2', confidence: 0.9,
      method: 'amount_date', status: 'suggested' },
  ],
};
```

## Step 3 — Store API (the backend contract)

At the bottom of `js/data.js`, expose a `store` whose **function signatures mirror
`docs/assets/api.md`**. This object is the contract the Go backend later implements.

```js
const LATENCY = 200;
const delay = (fn) => (...args) =>
  new Promise((res) => setTimeout(() => res(fn(...args)), LATENCY));

// load from localStorage or seed
let db = JSON.parse(localStorage.getItem('fintrack-mock')) || structuredClone(seed);
const save = () => localStorage.setItem('fintrack-mock', JSON.stringify(db));

const store = {
  me:        delay(() => db.user),
  session:   null,                       // set by the login screen

  listAccounts:        delay(() => db.accounts),
  createAccount:       delay((input) => { const a = { id: uid(), ...input }; db.accounts.push(a); save(); return a; }),
  updateAccount:       delay((id, patch) => Object.assign(db.accounts.find(a => a.id === id), patch)),
  deleteAccount:       delay((id) => { db.accounts = db.accounts.filter(a => a.id !== id); save(); }),

  listTransactions:    delay((q = {}) => filterTxs(db.transactions, q)),
  createTransaction:   delay((input) => { const t = { id: uid(), ...input }; db.transactions.push(t); save(); return t; }),
  updateTransaction:   delay((id, patch) => Object.assign(db.transactions.find(t => t.id === id), patch)),
  deleteTransaction:   delay((id) => { db.transactions = db.transactions.filter(t => t.id !== id); save(); }),

  listCategories:      delay(() => db.categories),
  listInvestments:    delay(() => db.investments),   // read-only (Pluggy)
  // ... households/memberships, connections + sync, reconcile/match/ignore
};

const uid = () => Math.random().toString(36).slice(2, 10);
```

> `structuredClone` needs a modern browser; fall back to `JSON.parse(JSON.stringify(seed))`.

## Step 4 — Hash router & screens (`js/app.js`)

```js
const routes = {
  '#/login':         renderLogin,
  '#/':              renderDashboard,
  '#/accounts':      renderAccounts,
  '#/accounts/new':  renderAccountForm,
  '#/transactions':  renderTransactions,
  '#/categories':    renderCategories,
  '#/households':    renderHouseholds,
  '#/connect':       renderConnect,
  '#/reconcile':     renderReconcile,
};

function navigate() {
  renderSidebar();
  const fn = routes[location.hash] || routes['#/'];
  if (!store.session && location.hash !== '#/login') { location.hash = '#/login'; return; }
  fn();
}
window.addEventListener('hashchange', navigate);
navigate();
```

Each screen is a function that sets `app.innerHTML` to a template string and attaches listeners.
Example:

```js
function renderAccounts() {
  app.innerHTML = `
    <h1>Accounts</h1>
    <button id="new-account">New account</button>
    <table id="accounts-table"></table>`;
  store.listAccounts().then((accounts) => {
    accountsTable.innerHTML = accounts.map((a) =>
      `<tr><td>${a.name}</td><td>${a.type}</td><td>${money(a.balance, a.currency)}</td></tr>`
    ).join('');
  });
  newAccount.onclick = () => (location.hash = '#/accounts/new');
}
```

Add `money()` (minor units → formatted string) in `js/data.js`.

## Step 5 — Screens to build

Shared layout: sidebar nav + **context switcher** ("Viewing": Personal vs each household) + user
menu. Accounts, transactions, categories and investments are scoped to the selected space.

| Route | Screen | Feature | Informs part |
|-------|--------|---------|--------------|
| `#/login` | mock sign-in (button sets `store.session`) | auth | 01 |
| `#/` | dashboard: balances, recent transactions | overview | 03 |
| `#/accounts` | list + delete | accounts | 02 |
| `#/accounts/new` (+ edit) | form; credit-card fields (`type`, `creditLimit`) | accounts | 02 |
| `#/accounts/:id` | detail + its transactions | accounts | 02/03 |
| `#/transactions` | list + filters (account/date/category/type/status) + pagination | transactions | 03 |
| `#/transactions/new` (+ edit) | form + category picker | transactions | 03 |
| `#/investments` | list positions (type/subtype, invested vs current, gain/loss) | investments | 05 |
| `#/categories` | manage categories | categories | 03/04 |
| `#/households` | create household, invite, roles | households | 04 |
| `#/connect` | mock Pluggy connect (button creates a connection + imports synced txns) | pluggy | 05 |
| `#/reconcile` | unmatched + suggested matches; confirm/ignore | reconciliation | 06 |

## Step 6 — Refine

Iterate on the UX until every flow feels right. This is the whole point — changes are cheap now.

## Definition of done

- [ ] Opens by loading `index.html` (or a static server) — no build, no install.
- [ ] Every feature has a screen reachable from the sidebar.
- [ ] All CRUD works against `store` and persists across refresh (localStorage).
- [ ] Reconciliation screen shows suggestions and confirm/ignore works.
- [ ] Money renders from minor units (no floats).
- [ ] `store` function signatures match `docs/assets/api.md`.

## Using it as the base

- It is a **UI spec + API contract**, not shipped code:
  - The React app re-implements these screens (same routes, same flows).
  - The Go backend implements the `store` function signatures + `assets/api.md`.
- Each screen maps to a part (table above) — start the corresponding part using the screen as its
  acceptance target.
