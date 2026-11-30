'use strict';

/* =========================================================================
 * Fintrack mock — hash router + screens.
 *
 * Each screen is an async function that renders into #app and wires up
 * interactions against the `store` (the backend contract in data.js).
 * ========================================================================= */

const app = document.getElementById('app');
const sidebar = document.getElementById('sidebar');

/* ---- small helpers ---------------------------------------------------- */

const esc = (s) =>
  String(s ?? '').replace(/[&<>"']/g, (c) => ({
    '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;',
  }[c]));

const val = (id) => {
  const e = document.getElementById(id);
  return e ? e.value : '';
};

const badge = (text, cls) => `<span class="badge badge-${cls || 'default'}">${esc(text)}</span>`;

const moneySpan = (cents, currency) => {
  const cls = cents < 0 ? 'neg' : 'pos';
  return `<span class="${cls}">${esc(money(cents, currency))}</span>`;
};

const initials = (name) =>
  String(name || '?').trim().split(/\s+/).slice(0, 2).map((w) => w[0]).join('').toUpperCase();

const moneyPlain = (cents) => {
  const neg = cents < 0;
  const abs = Math.abs(cents);
  const whole = Math.floor(abs / 100);
  const frac = String(abs % 100).padStart(2, '0');
  return (neg ? '-' : '') + whole + '.' + frac;
};

// Parse a human decimal ("12.50", "1.250,00", "-80") into integer minor units — no floats.
function parseAmount(str) {
  let s = String(str).trim().replace(/\s/g, '');
  const neg = s.startsWith('-');
  s = s.replace('-', '');
  let whole, frac;
  if (s.includes(',')) {
    s = s.replace(/\./g, '');
    const parts = s.split(',');
    whole = parts[0]; frac = parts[1] || '';
  } else {
    s = s.replace(/,/g, '');
    const parts = s.split('.');
    whole = parts[0]; frac = parts[1] || '';
  }
  whole = (whole || '0').replace(/[^0-9]/g, '') || '0';
  frac = (frac || '').replace(/[^0-9]/g, '').padEnd(2, '0').slice(0, 2);
  const cents = parseInt(whole, 10) * 100 + parseInt(frac, 10);
  return neg ? -cents : cents;
}

const ACCOUNT_TYPES = ['checking', 'savings', 'credit_card', 'cash', 'investment', 'other'];
const TX_TYPES = ['income', 'expense', 'transfer'];
const TX_STATUSES = ['posted', 'pending'];
const ROLES = ['owner', 'admin', 'member'];

/* ---- router ----------------------------------------------------------- */

const routes = [
  { pattern: '#/login', fn: renderLogin },
  { pattern: '#/', fn: renderDashboard },
  { pattern: '#/accounts', fn: renderAccounts },
  { pattern: '#/accounts/new', fn: () => renderAccountForm() },
  { pattern: '#/accounts/:id/edit', fn: (p) => renderAccountForm(p.id) },
  { pattern: '#/accounts/:id', fn: (p) => renderAccountDetail(p.id) },
  { pattern: '#/transactions', fn: renderTransactions },
  { pattern: '#/transactions/new', fn: () => renderTransactionForm() },
  { pattern: '#/transactions/:id/edit', fn: (p) => renderTransactionForm(p.id) },
  { pattern: '#/categories', fn: renderCategories },
  { pattern: '#/households', fn: renderHouseholds },
  { pattern: '#/connect', fn: renderConnect },
  { pattern: '#/reconcile', fn: renderReconcile },
];

function matchRoute(hash) {
  const path = (hash || '#/').split('?')[0];
  for (const r of routes) {
    const segs = r.pattern.split('/');
    const parts = path.split('/');
    if (segs.length !== parts.length) continue;
    const params = {};
    let ok = true;
    for (let i = 0; i < segs.length; i++) {
      if (segs[i].startsWith(':')) params[segs[i].slice(1)] = decodeURIComponent(parts[i]);
      else if (segs[i] !== parts[i]) { ok = false; break; }
    }
    if (ok) return { fn: r.fn, params };
  }
  return { fn: renderDashboard, params: {} };
}

function isActive(link, hash) {
  if (link === '#/') return hash === '' || hash === '#/' || hash === '#/login';
  return hash === link || hash.startsWith(link + '/');
}

/* ---- shell ------------------------------------------------------------ */

function renderSidebar() {
  const me = store.session;
  if (!me) { sidebar.innerHTML = ''; return; }
  const links = [
    ['#/', 'Dashboard'],
    ['#/accounts', 'Accounts'],
    ['#/transactions', 'Transactions'],
    ['#/categories', 'Categories'],
    ['#/households', 'Households'],
    ['#/connect', 'Connect'],
    ['#/reconcile', 'Reconcile'],
  ];
  sidebar.innerHTML = `
    <div class="sidebar-brand">Fintrack</div>
    <nav class="nav">
      ${links.map(([href, label]) =>
        `<a href="${href}" class="${isActive(href, location.hash) ? 'active' : ''}">${label}</a>`).join('')}
    </nav>
    <div class="sidebar-user">
      <div class="avatar">${esc(initials(me.displayName || me.email))}</div>
      <div class="user-info">
        <div class="user-name">${esc(me.displayName || '')}</div>
        <div class="user-email">${esc(me.email)}</div>
      </div>
      <div class="user-actions">
        <button class="btn btn-sm btn-ghost" data-action="reset-data">Reset</button>
        <button class="btn btn-sm btn-ghost" data-action="signout">Sign out</button>
      </div>
    </div>`;
}

function navigate() {
  renderSidebar();
  const { fn, params } = matchRoute(location.hash);
  if (!store.session && location.hash !== '#/login') {
    location.hash = '#/login';
    return;
  }
  app.innerHTML = '<div class="loading">Loading…</div>';
  fn(params);
}

window.addEventListener('hashchange', navigate);

/* ---- screens ---------------------------------------------------------- */

function renderLogin() {
  app.innerHTML = `
    <div class="login">
      <div class="login-card">
        <h1>Fintrack</h1>
        <p>Personal finance tracker — accounts, transactions & reconciliation.</p>
        <button id="signin" class="btn btn-primary">Sign in with Google</button>
        <p class="hint" style="margin-top:14px">Mock auth — click to continue as Igo.</p>
      </div>
    </div>`;
  document.getElementById('signin').onclick = async () => {
    const user = await store.me();
    store.session = { ...user, token: 'mock-jwt' };
    localStorage.setItem('fintrack-session', JSON.stringify(store.session));
    location.hash = '#/';
  };
}

async function renderDashboard() {
  const [{ data: accounts }, { data: txs }, { data: cats }] = await Promise.all([
    store.listAccounts(), store.listTransactions({ limit: 100 }), store.listCategories(),
  ]);
  const catMap = Object.fromEntries(cats.map((c) => [c.id, c]));
  const acctMap = Object.fromEntries(accounts.map((a) => [a.id, a]));

  // totals per currency
  const totals = {};
  for (const a of accounts) {
    totals[a.currency] = (totals[a.currency] || 0) + (a.balance || 0);
  }

  const recent = txs.slice(0, 6);

  app.innerHTML = `
    <div class="page">
      <header class="page-header">
        <h1>Dashboard</h1>
        <p class="muted">Welcome back, ${esc(store.session.displayName || '')}.</p>
      </header>

      <div class="cards">
        ${Object.entries(totals).map(([cur, total]) => `
          <div class="card stat">
            <div class="label">Total balance · ${esc(cur)}</div>
            <div class="value">${moneySpan(total, cur)}</div>
            <div class="sub">${accounts.filter((a) => a.currency === cur).length} account(s)</div>
          </div>`).join('') || '<div class="card stat"><div class="label">No accounts yet</div></div>'}
      </div>

      <div class="page-actions">
        <a class="btn btn-primary" href="#/transactions/new">New transaction</a>
        <a class="btn" href="#/accounts/new">Add account</a>
        <a class="btn" href="#/connect">Connect bank</a>
      </div>

      <section class="section">
        <h2 class="section-title">Recent transactions</h2>
        <div class="table-wrap">
          <table>
            <thead>
              <tr><th>Date</th><th>Description</th><th>Account</th><th>Category</th><th class="num">Amount</th></tr>
            </thead>
            <tbody>
              ${recent.map((t) => `
                <tr>
                  <td>${esc(t.date)}</td>
                  <td>${esc(t.description || '—')}</td>
                  <td>${esc((acctMap[t.accountId] || {}).name || t.accountId)}</td>
                  <td>${t.categoryId ? esc((catMap[t.categoryId] || {}).name || '—') : '—'}</td>
                  <td class="num">${moneySpan(t.amount, t.currency)}</td>
                </tr>`).join('') || '<tr><td colspan="5" class="empty">No transactions yet.</td></tr>'}
            </tbody>
          </table>
        </div>
        <p style="margin-top:10px"><a href="#/transactions">View all transactions →</a></p>
      </section>
    </div>`;
}

async function renderAccounts() {
  const { data: accounts } = await store.listAccounts();
  const { data: households } = await store.listHouseholds();
  const hhMap = Object.fromEntries(households.map((h) => [h.id, h]));
  const ownerLabel = (a) =>
    a.ownerType === 'household' ? `Shared · ${(hhMap[a.ownerHouseholdId] || {}).name || '—'}`
      : a.ownerType === 'user' ? (a.ownerUserId === store.session.id ? 'Personal' : 'Other user')
      : '—';

  app.innerHTML = `
    <div class="page">
      <header class="page-header">
        <h1>Accounts</h1>
        <p class="muted">Personal and shared accounts, in their native currency.</p>
      </header>
      <div class="page-actions">
        <a class="btn btn-primary" href="#/accounts/new">New account</a>
      </div>
      <div class="table-wrap">
        <table>
          <thead>
            <tr><th>Name</th><th>Type</th><th>Currency</th><th class="num">Balance</th><th>Owner</th><th>Source</th><th>Status</th><th></th></tr>
          </thead>
          <tbody>
            ${accounts.map((a) => `
              <tr>
                <td><a href="#/accounts/${a.id}">${esc(a.name)}</a></td>
                <td>${badge(a.type, a.type)}</td>
                <td>${esc(a.currency)}</td>
                <td class="num">${moneySpan(a.balance || 0, a.currency)}</td>
                <td>${esc(ownerLabel(a))}</td>
                <td>${badge(a.source, a.source)}</td>
                <td>${badge(a.status, a.status)}</td>
                <td class="actions">
                  <button class="btn btn-sm btn-ghost" data-action="account-edit" data-id="${a.id}">Edit</button>
                  <button class="btn btn-sm btn-ghost danger" data-action="account-delete" data-id="${a.id}">Delete</button>
                </td>
              </tr>`).join('') || '<tr><td colspan="8" class="empty">No accounts yet.</td></tr>'}
          </tbody>
        </table>
      </div>
    </div>`;
}

async function renderAccountDetail(id) {
  const a = await store.getAccount(id);
  if (!a) { app.innerHTML = '<div class="page"><p class="muted">Account not found.</p></div>'; return; }
  const [{ data: txs }, { data: cats }, { data: households }] = await Promise.all([
    store.listTransactions({ accountId: id, limit: 200 }),
    store.listCategories(),
    store.listHouseholds(),
  ]);
  const catMap = Object.fromEntries(cats.map((c) => [c.id, c]));
  const hh = households.find((h) => h.id === a.ownerHouseholdId);

  app.innerHTML = `
    <div class="page">
      <header class="page-header">
        <h1>${esc(a.name)}</h1>
        <p class="muted">
          ${esc(a.type)} · ${esc(a.currency)}${a.institution ? ' · ' + esc(a.institution) : ''} ·
          ${a.ownerType === 'household' ? 'Shared · ' + esc(hh ? hh.name : '—') : 'Personal'}
        </p>
      </header>
      <div class="cards">
        <div class="card stat"><div class="label">Balance</div><div class="value">${moneySpan(a.balance || 0, a.currency)}</div></div>
        ${a.type === 'credit_card' ? `<div class="card stat"><div class="label">Credit limit</div><div class="value">${esc(money(a.creditLimit || 0, a.currency))}</div></div>` : ''}
        <div class="card stat"><div class="label">Status</div><div class="value">${badge(a.status, a.status)}</div></div>
      </div>
      <div class="page-actions">
        <a class="btn" href="#/accounts/${a.id}/edit">Edit</a>
        <a class="btn" href="#/transactions/new">Add transaction</a>
      </div>
      <section class="section">
        <h2 class="section-title">Transactions</h2>
        <div class="table-wrap">
          <table>
            <thead><tr><th>Date</th><th>Description</th><th>Category</th><th>Type</th><th class="num">Amount</th></tr></thead>
            <tbody>
              ${txs.map((t) => `
                <tr>
                  <td>${esc(t.date)}</td>
                  <td>${esc(t.description || '—')}</td>
                  <td>${t.categoryId ? esc((catMap[t.categoryId] || {}).name || '—') : '—'}</td>
                  <td>${badge(t.type, t.type)}</td>
                  <td class="num">${moneySpan(t.amount, t.currency)}</td>
                </tr>`).join('') || '<tr><td colspan="5" class="empty">No transactions on this account.</td></tr>'}
            </tbody>
          </table>
        </div>
      </section>
    </div>`;
}

function accountTypeOptions(sel) {
  return ACCOUNT_TYPES.map((t) => `<option value="${t}" ${t === sel ? 'selected' : ''}>${t.replace('_', ' ')}</option>`).join('');
}

async function renderAccountForm(id) {
  const editing = !!id;
  const a = editing ? await store.getAccount(id) : null;
  const { data: households } = await store.listHouseholds();

  app.innerHTML = `
    <div class="page">
      <header class="page-header"><h1>${editing ? 'Edit account' : 'New account'}</h1></header>
      <form id="acct-form" class="form card">
        <div class="form-row">
          <div class="field"><label>Name</label><input name="name" required value="${esc(a?.name || '')}"></div>
          <div class="field"><label>Type</label><select name="type" id="acct-type">${accountTypeOptions(a?.type || 'checking')}</select></div>
        </div>
        <div class="form-row">
          <div class="field"><label>Currency (ISO 4217)</label><input name="currency" value="${esc(a?.currency || 'BRL')}" list="currencies"></div>
          <div class="field"><label>Institution</label><input name="institution" value="${esc(a?.institution || '')}"></div>
        </div>
        <div class="form-row">
          <div class="field"><label>Account number</label><input name="accountNumber" value="${esc(a?.accountNumber || '')}"></div>
          <div class="field"><label>Balance</label><input name="balance" inputmode="decimal" value="${a ? moneyPlain(a.balance || 0) : ''}" placeholder="0.00"></div>
        </div>
        <div class="field" id="credit-limit-field" ${a?.type === 'credit_card' ? '' : 'hidden'}>
          <label>Credit limit</label>
          <input name="creditLimit" inputmode="decimal" value="${a?.creditLimit != null ? moneyPlain(a.creditLimit) : ''}" placeholder="0.00">
        </div>
        <div class="form-row">
          <div class="field"><label>Owner</label>
            <select name="ownerType" id="acct-owner">
              <option value="user" ${!a || a.ownerType === 'user' ? 'selected' : ''}>Personal (me)</option>
              <option value="household" ${a?.ownerType === 'household' ? 'selected' : ''}>Shared (household)</option>
            </select>
          </div>
          <div class="field" id="household-field" ${a?.ownerType === 'household' ? '' : 'hidden'}>
            <label>Household</label>
            <select name="ownerHouseholdId">
              ${households.map((h) => `<option value="${h.id}" ${a?.ownerHouseholdId === h.id ? 'selected' : ''}>${esc(h.name)}</option>`).join('') || '<option value="">No households yet</option>'}
            </select>
          </div>
        </div>
        <div class="form-actions">
          <button type="button" class="btn btn-ghost" data-action="back">Cancel</button>
          <button type="submit" class="btn btn-primary">${editing ? 'Save' : 'Create'}</button>
        </div>
      </form>
    </div>`;

  document.getElementById('acct-type').addEventListener('change', (e) => {
    document.getElementById('credit-limit-field').hidden = e.target.value !== 'credit_card';
  });
  document.getElementById('acct-owner').addEventListener('change', (e) => {
    document.getElementById('household-field').hidden = e.target.value !== 'household';
  });
  document.getElementById('acct-form').addEventListener('submit', (e) => {
    e.preventDefault();
    const f = new FormData(e.target);
    const type = f.get('type');
    const ownerType = f.get('ownerType');
    const input = {
      name: f.get('name'),
      type,
      currency: f.get('currency').toUpperCase(),
      institution: f.get('institution') || null,
      accountNumber: f.get('accountNumber') || null,
      balance: f.get('balance') ? parseAmount(f.get('balance')) : 0,
      creditLimit: type === 'credit_card' ? (f.get('creditLimit') ? parseAmount(f.get('creditLimit')) : 0) : null,
      ownerType,
      ownerUserId: ownerType === 'user' ? (store.session && store.session.id) : null,
      ownerHouseholdId: ownerType === 'household' ? f.get('ownerHouseholdId') : null,
      source: a ? a.source : 'manual',
      status: a ? a.status : 'active',
    };
    const op = editing ? store.updateAccount(id, input) : store.createAccount(input);
    op.then(() => { location.hash = '#/accounts'; });
  });
}

/* ---- transactions ----------------------------------------------------- */

const TX_PAGE_SIZE = 10;
let txPage = 0;

async function renderTransactions() {
  txPage = 0;
  const [{ data: accounts }, { data: cats }] = await Promise.all([
    store.listAccounts(), store.listCategories(),
  ]);

  app.innerHTML = `
    <div class="page">
      <header class="page-header">
        <h1>Transactions</h1>
        <p class="muted">Filter, edit and delete. Amounts are in each account's currency.</p>
      </header>
      <div class="page-actions">
        <a class="btn btn-primary" href="#/transactions/new">New transaction</a>
      </div>

      <div class="filters">
        <div class="field"><label>Account</label>
          <select id="f-account"><option value="">All</option>
            ${accounts.map((a) => `<option value="${a.id}">${esc(a.name)}</option>`).join('')}
          </select></div>
        <div class="field"><label>Type</label>
          <select id="f-type"><option value="">All</option>
            ${TX_TYPES.map((t) => `<option value="${t}">${t}</option>`).join('')}
          </select></div>
        <div class="field"><label>Status</label>
          <select id="f-status"><option value="">All</option>
            ${TX_STATUSES.map((s) => `<option value="${s}">${s}</option>`).join('')}
          </select></div>
        <div class="field"><label>Category</label>
          <select id="f-category"><option value="">All</option>
            ${cats.map((c) => `<option value="${c.id}">${esc(c.name)}</option>`).join('')}
          </select></div>
        <div class="field"><label>From</label><input type="date" id="f-from"></div>
        <div class="field"><label>To</label><input type="date" id="f-to"></div>
        <div class="field"><label>Search</label><input type="text" id="f-search" placeholder="description…"></div>
      </div>

      <div class="table-wrap">
        <table id="txs-table">
          <thead>
            <tr><th>Date</th><th>Description</th><th>Account</th><th>Category</th><th>Type</th><th class="num">Amount</th><th>Status</th><th></th></tr>
          </thead>
          <tbody id="txs-tbody"></tbody>
        </table>
        <div class="pagination">
          <span id="tx-pageinfo" class="muted"></span>
          <button id="tx-prev" class="btn btn-sm">Prev</button>
          <button id="tx-next" class="btn btn-sm">Next</button>
        </div>
      </div>
    </div>`;

  for (const id of ['f-account', 'f-type', 'f-status', 'f-category']) {
    document.getElementById(id).addEventListener('change', () => { txPage = 0; refreshTxs(); });
  }
  for (const id of ['f-from', 'f-to']) {
    document.getElementById(id).addEventListener('change', () => { txPage = 0; refreshTxs(); });
  }
  document.getElementById('f-search').addEventListener('input', () => { txPage = 0; refreshTxs(); });
  document.getElementById('tx-prev').addEventListener('click', () => { if (txPage > 0) { txPage--; refreshTxs(); } });
  document.getElementById('tx-next').addEventListener('click', () => { txPage++; refreshTxs(); });

  refreshTxs();
}

async function refreshTxs() {
  const q = {
    accountId: val('f-account') || undefined,
    type: val('f-type') || undefined,
    status: val('f-status') || undefined,
    categoryId: val('f-category') || undefined,
    from: val('f-from') || undefined,
    to: val('f-to') || undefined,
    search: val('f-search') || undefined,
    limit: TX_PAGE_SIZE,
    offset: txPage * TX_PAGE_SIZE,
  };
  const [{ data, meta }, { data: accounts }, { data: cats }] = await Promise.all([
    store.listTransactions(q), store.listAccounts(), store.listCategories(),
  ]);
  const acctMap = Object.fromEntries(accounts.map((a) => [a.id, a]));
  const catMap = Object.fromEntries(cats.map((c) => [c.id, c]));
  const tbody = document.getElementById('txs-tbody');
  if (!tbody) return;

  tbody.innerHTML = data.length === 0
    ? '<tr><td colspan="8" class="empty">No transactions found.</td></tr>'
    : data.map((t) => `
      <tr>
        <td>${esc(t.date)}</td>
        <td>${esc(t.description || '—')}</td>
        <td>${esc((acctMap[t.accountId] || {}).name || t.accountId)}</td>
        <td>${t.categoryId ? esc((catMap[t.categoryId] || {}).name || '—') : '—'}</td>
        <td>${badge(t.type, t.type)}</td>
        <td class="num">${moneySpan(t.amount, t.currency)}</td>
        <td>${badge(t.status, t.status)}</td>
        <td class="actions">
          <button class="btn btn-sm btn-ghost" data-action="tx-edit" data-id="${t.id}">Edit</button>
          <button class="btn btn-sm btn-ghost danger" data-action="tx-delete" data-id="${t.id}">Delete</button>
        </td>
      </tr>`).join('');

  const totalPages = Math.max(1, Math.ceil(meta.total / TX_PAGE_SIZE));
  document.getElementById('tx-prev').disabled = txPage <= 0;
  document.getElementById('tx-next').disabled = txPage >= totalPages - 1;
  document.getElementById('tx-pageinfo').textContent = `Page ${txPage + 1} of ${totalPages} · ${meta.total} total`;
}

async function renderTransactionForm(id) {
  const editing = !!id;
  const t = editing ? await store.getTransaction(id) : null;
  const [{ data: accounts }, { data: cats }] = await Promise.all([
    store.listAccounts(), store.listCategories(),
  ]);

  const cur = t ? t.currency : (accounts[0] ? accounts[0].currency : 'BRL');

  app.innerHTML = `
    <div class="page">
      <header class="page-header"><h1>${editing ? 'Edit transaction' : 'New transaction'}</h1></header>
      <form id="tx-form" class="form card">
        <div class="form-row">
          <div class="field"><label>Account</label>
            <select name="accountId" id="tx-account" required>
              ${accounts.map((a) => `<option value="${a.id}" ${t?.accountId === a.id ? 'selected' : ''}>${esc(a.name)} (${esc(a.currency)})</option>`).join('')}
            </select>
          </div>
          <div class="field"><label>Type</label>
            <select name="type" id="tx-type">
              ${TX_TYPES.map((x) => `<option value="${x}" ${t?.type === x ? 'selected' : ''}>${x}</option>`).join('')}
            </select>
          </div>
        </div>
        <div class="form-row">
          <div class="field"><label>Amount</label>
            <input name="amount" inputmode="decimal" required value="${t ? moneyPlain(Math.abs(t.amount)) : ''}" placeholder="0.00">
            <span class="hint" id="tx-cur">Currency: ${esc(cur)} — sign is applied from type (income + / expense −).</span>
          </div>
          <div class="field"><label>Date</label><input type="date" name="date" required value="${esc(t?.date || today())}"></div>
        </div>
        <div class="field"><label>Description</label><input name="description" value="${esc(t?.description || '')}"></div>
        <div class="form-row">
          <div class="field"><label>Category</label>
            <select name="categoryId"><option value="">— none —</option>
              ${cats.map((c) => `<option value="${c.id}" ${t?.categoryId === c.id ? 'selected' : ''}>${esc(c.name)}${c.ownerType === 'household' ? ' (shared)' : ''}</option>`).join('')}
            </select>
          </div>
          <div class="field"><label>Status</label>
            <select name="status">
              ${TX_STATUSES.map((s) => `<option value="${s}" ${t?.status === s || (!t && s === 'posted') ? 'selected' : ''}>${s}</option>`).join('')}
            </select>
          </div>
        </div>
        <div class="field"><label>Note</label><input name="note" value="${esc(t?.note || '')}"></div>
        <div class="field"><label>Tags (comma separated)</label><input name="tags" value="${esc((t?.tags || []).join(', '))}"></div>
        <div class="form-actions">
          <button type="button" class="btn btn-ghost" data-action="back">Cancel</button>
          <button type="submit" class="btn btn-primary">${editing ? 'Save' : 'Create'}</button>
        </div>
      </form>
    </div>`;

  const currencyFor = (accountId) => (accounts.find((a) => a.id === accountId) || {}).currency || 'BRL';

  document.getElementById('tx-account').addEventListener('change', (e) => {
    document.getElementById('tx-cur').textContent = `Currency: ${currencyFor(e.target.value)} — sign is applied from type (income + / expense −).`;
  });

  document.getElementById('tx-form').addEventListener('submit', (e) => {
    e.preventDefault();
    const f = new FormData(e.target);
    const type = f.get('type');
    const accountId = f.get('accountId');
    let amount = parseAmount(f.get('amount'));
    if (type === 'expense') amount = -Math.abs(amount);
    if (type === 'income') amount = Math.abs(amount);
    const tags = f.get('tags') ? String(f.get('tags')).split(',').map((s) => s.trim()).filter(Boolean) : [];
    const input = {
      accountId,
      amount,
      currency: currencyFor(accountId),
      date: f.get('date'),
      description: f.get('description'),
      categoryId: f.get('categoryId') || null,
      type,
      status: f.get('status'),
      note: f.get('note') || null,
      tags,
    };
    const op = editing ? store.updateTransaction(id, input) : store.createTransaction(input);
    op.then(() => { location.hash = '#/transactions'; });
  });
}

/* ---- categories ------------------------------------------------------- */

async function renderCategories() {
  const [{ data: cats }, { data: households }] = await Promise.all([
    store.listCategories(), store.listHouseholds(),
  ]);
  const personal = cats.filter((c) => c.ownerType === 'user');
  const shared = cats.filter((c) => c.ownerType === 'household');

  const row = (c) => `
    <div class="list-row">
      <div class="grow"><div class="title">${esc(c.name)}</div></div>
      <button class="btn btn-sm btn-ghost" data-action="category-edit" data-id="${c.id}" data-name="${esc(c.name)}">Rename</button>
      <button class="btn btn-sm btn-ghost danger" data-action="category-delete" data-id="${c.id}">Delete</button>
    </div>`;

  app.innerHTML = `
    <div class="page">
      <header class="page-header">
        <h1>Categories</h1>
        <p class="muted">Personal categories are private; shared categories are visible to your household.</p>
      </header>

      <form id="cat-form" class="card inline-form" style="margin-bottom:20px">
        <input name="name" placeholder="Category name" required style="max-width:220px">
        <select name="ownerType" id="cat-owner">
          <option value="user">Personal</option>
          <option value="household">Shared</option>
        </select>
        <select name="ownerHouseholdId" id="cat-household" hidden>
          ${households.map((h) => `<option value="${h.id}">${esc(h.name)}</option>`).join('') || '<option value="">No households</option>'}
        </select>
        <button class="btn btn-primary" type="submit">Add category</button>
      </form>

      <div class="split">
        <section class="section">
          <h2 class="section-title">Personal</h2>
          <div class="table-wrap">${personal.length ? personal.map(row).join('') : '<p class="empty">No personal categories.</p>'}</div>
        </section>
        <section class="section">
          <h2 class="section-title">Shared</h2>
          <div class="table-wrap">${shared.length ? shared.map(row).join('') : '<p class="empty">No shared categories.</p>'}</div>
        </section>
      </div>
    </div>`;

  document.getElementById('cat-owner').addEventListener('change', (e) => {
    document.getElementById('cat-household').hidden = e.target.value !== 'household';
  });
  document.getElementById('cat-form').addEventListener('submit', (e) => {
    e.preventDefault();
    const f = new FormData(e.target);
    const ownerType = f.get('ownerType');
    store.createCategory({
      name: f.get('name'),
      ownerType,
      ownerUserId: ownerType === 'user' ? (store.session && store.session.id) : null,
      ownerHouseholdId: ownerType === 'household' ? f.get('ownerHouseholdId') : null,
    }).then(() => renderCategories());
  });
}

/* ---- households ------------------------------------------------------- */

async function renderHouseholds() {
  const { data: households } = await store.listHouseholds();
  const memberships = {};
  for (const h of households) {
    memberships[h.id] = (await store.listMemberships(h.id)).data;
  }

  app.innerHTML = `
    <div class="page">
      <header class="page-header">
        <h1>Households</h1>
        <p class="muted">Share accounts and categories with people you trust.</p>
      </header>

      <form id="hh-form" class="card inline-form" style="margin-bottom:20px">
        <input name="name" placeholder="Household name" required style="max-width:240px">
        <button class="btn btn-primary" type="submit">Create household</button>
      </form>

      ${households.map((h) => `
        <section class="section">
          <h2 class="section-title">${esc(h.name)}</h2>
          <div class="table-wrap">
            <table>
              <thead><tr><th>Member</th><th>Email</th><th>Role</th><th></th></tr></thead>
              <tbody>
                ${memberships[h.id].map((m) => {
                  const u = m.user || { email: m.userId, displayName: 'User ' + m.userId };
                  return `
                  <tr>
                    <td>${esc(u.displayName)}${m.userId === (store.session && store.session.id) ? ' <span class="muted">(you)</span>' : ''}</td>
                    <td>${esc(u.email)}</td>
                    <td>
                      <select class="role-select" data-role data-household="${h.id}" data-user="${m.userId}">
                        ${ROLES.map((r) => `<option value="${r}" ${m.role === r ? 'selected' : ''}>${r}</option>`).join('')}
                      </select>
                    </td>
                    <td class="actions">
                      ${m.userId !== (store.session && store.session.id)
                        ? `<button class="btn btn-sm btn-ghost danger" data-action="member-remove" data-id="${m.userId}" data-household="${h.id}">Remove</button>`
                        : ''}
                    </td>
                  </tr>`;
                }).join('')}
              </tbody>
            </table>
          </div>
          <form class="card inline-form" style="margin-top:10px" data-invite="${h.id}">
            <input name="email" type="email" placeholder="member@example.com" required style="max-width:240px">
            <select name="role">${ROLES.map((r) => `<option value="${r}" ${r === 'member' ? 'selected' : ''}>${r}</option>`).join('')}</select>
            <button class="btn" type="submit">Invite</button>
          </form>
        </section>`).join('') || '<p class="empty">No households yet — create one above.</p>'}
    </div>`;

  document.getElementById('hh-form').addEventListener('submit', (e) => {
    e.preventDefault();
    const name = new FormData(e.target).get('name');
    store.createHousehold(name).then(() => renderHouseholds());
  });

  document.querySelectorAll('[data-invite]').forEach((form) => {
    form.addEventListener('submit', (e) => {
      e.preventDefault();
      const f = new FormData(e.target);
      store.addMember(form.dataset.invite, { email: f.get('email'), role: f.get('role') }).then((m) => {
        if (m === null) alert('That user is already a member.');
        else renderHouseholds();
      });
    });
  });
}

/* ---- connect ---------------------------------------------------------- */

async function renderConnect() {
  const { data: conns } = await store.listConnections();

  app.innerHTML = `
    <div class="page">
      <header class="page-header">
        <h1>Connect</h1>
        <p class="muted">Link bank & credit-card accounts via Pluggy (read-only).</p>
      </header>

      <div class="cards">
        <div class="card conn-card">
          <h3>Nubank</h3><p>Checking & credit card</p>
          <button class="btn btn-primary" data-action="conn-connect" data-institution="Nubank">Connect Nubank</button>
        </div>
        <div class="card conn-card">
          <h3>Banco Inter</h3><p>Checking</p>
          <button class="btn btn-primary" data-action="conn-connect" data-institution="Banco Inter">Connect Banco Inter</button>
        </div>
      </div>

      <section class="section">
        <h2 class="section-title">Connected institutions</h2>
        <div class="table-wrap">
          <table>
            <thead><tr><th>Institution</th><th>Status</th><th>Last synced</th><th></th></tr></thead>
            <tbody id="conn-tbody"></tbody>
          </table>
        </div>
      </section>
    </div>`;

  const tbody = document.getElementById('conn-tbody');
  tbody.innerHTML = conns.length === 0
    ? '<tr><td colspan="4" class="empty">No connections yet.</td></tr>'
    : conns.map((c) => `
      <tr>
        <td>${esc(c.institutionName)}</td>
        <td>${badge(c.status, c.status)}</td>
        <td>${esc(c.lastSyncedAt ? new Date(c.lastSyncedAt).toLocaleString() : '—')}</td>
        <td class="actions"><button class="btn btn-sm" data-action="conn-sync" data-id="${c.id}">Sync now</button></td>
      </tr>`).join('');
}

/* ---- reconcile -------------------------------------------------------- */

async function renderReconcile() {
  const [{ data: suggestions }, { data: unmatched }, { data: matched }] = await Promise.all([
    store.listSuggestions(), store.listUnmatched(), store.listMatched(),
  ]);
  const { data: allTxs } = await store.listTransactions({ limit: 1000 });
  const manualTxs = allTxs.filter((t) => t.source === 'manual');

  app.innerHTML = `
    <div class="page">
      <header class="page-header">
        <h1>Reconcile</h1>
        <p class="muted">Match synced (Pluggy) transactions against your manual entries to avoid double-counting.</p>
      </header>

      <section class="section">
        <h2 class="section-title">Suggestions (${suggestions.length})</h2>
        <div class="table-wrap">
          ${suggestions.length
            ? suggestions.map((m) => `
              <div class="match-row">
                <div class="grow">
                  <div class="title">${esc(m.manual.description || 'Manual')} ${moneySpan(m.manual.amount, m.manual.currency)}</div>
                  <div class="sub">manual · ${esc(m.manual.date)} ↔ synced · ${esc(m.synced.date)} · ${esc(m.method)} · ${Math.round(m.confidence * 100)}%</div>
                </div>
                <button class="btn btn-sm btn-primary" data-action="rec-confirm" data-id="${m.id}">Confirm match</button>
                <button class="btn btn-sm btn-ghost danger" data-action="rec-ignore" data-id="${m.syncedTransactionId}">Ignore</button>
              </div>`).join('')
            : '<p class="empty">No suggestions — everything is matched.</p>'}
        </div>
      </section>

      <section class="section">
        <h2 class="section-title">Unmatched synced transactions (${unmatched.length})</h2>
        <div class="table-wrap">
          ${unmatched.length
            ? unmatched.map((t) => `
              <div class="match-row">
                <div class="grow">
                  <div class="title">${esc(t.description || '—')} ${moneySpan(t.amount, t.currency)}</div>
                  <div class="sub">${esc(t.date)} · synced · externalId ${esc(t.externalId || '')}</div>
                </div>
                <select id="match-${t.id}" class="role-select">
                  <option value="">Match to manual…</option>
                  ${manualTxs.map((m) => `<option value="${m.id}">${esc(m.description || 'tx')} · ${esc(money(m.amount, m.currency))}</option>`).join('')}
                </select>
                <button class="btn btn-sm btn-ghost" data-action="rec-match" data-id="${t.id}">Match</button>
                <button class="btn btn-sm btn-ghost danger" data-action="rec-ignore" data-id="${t.id}">Ignore</button>
              </div>`).join('')
            : '<p class="empty">No unmatched synced transactions.</p>'}
        </div>
      </section>

      <section class="section">
        <h2 class="section-title">Matched (${matched.length})</h2>
        <div class="table-wrap">
          ${matched.length
            ? matched.map((m) => `
              <div class="match-row">
                <div class="grow">
                  <div class="title">${esc(m.manual && m.manual.description || 'Manual')} ↔ ${esc(m.synced && m.synced.description || 'Synced')}</div>
                  <div class="sub">${moneySpan(m.synced.amount, m.synced.currency)} · ${esc(m.method)}</div>
                </div>
                ${badge('matched', 'posted')}
              </div>`).join('')
            : '<p class="empty">No confirmed matches yet.</p>'}
        </div>
      </section>
    </div>`;
}

/* ---- global action delegation ----------------------------------------- */

document.addEventListener('click', (e) => {
  const el = e.target.closest('[data-action]');
  if (!el) return;
  const action = el.dataset.action;
  const id = el.dataset.id;

  switch (action) {
    case 'back':
      history.back();
      break;
    case 'signout':
      store.session = null;
      localStorage.removeItem('fintrack-session');
      location.hash = '#/login';
      break;
    case 'reset-data':
      if (confirm('Reset all demo data?')) {
        localStorage.removeItem('fintrack-mock');
        localStorage.removeItem('fintrack-session');
        location.reload();
      }
      break;
    case 'account-edit':
      location.hash = `#/accounts/${id}/edit`;
      break;
    case 'account-delete':
      if (confirm('Delete this account and its transactions?')) {
        store.deleteAccount(id).then(() => {
          if (location.hash !== '#/accounts') location.hash = '#/accounts';
          else renderAccounts();
        });
      }
      break;
    case 'tx-edit':
      location.hash = `#/transactions/${id}/edit`;
      break;
    case 'tx-delete':
      if (confirm('Delete this transaction?')) store.deleteTransaction(id).then(() => refreshTxs());
      break;
    case 'category-edit': {
      const name = prompt('Category name', el.dataset.name || '');
      if (name) store.updateCategory(id, { name }).then(() => renderCategories());
      break;
    }
    case 'category-delete':
      if (confirm('Delete this category? Transactions keep their amounts but lose the category.')) {
        store.deleteCategory(id).then(() => renderCategories());
      }
      break;
    case 'member-remove':
      if (confirm('Remove this member?')) store.removeMember(el.dataset.household, id).then(() => renderHouseholds());
      break;
    case 'conn-connect':
      store.createConnection({ institution: el.dataset.institution }).then(() => renderConnect());
      break;
    case 'conn-sync':
      store.syncConnection(id).then(() => renderConnect());
      break;
    case 'rec-confirm':
      store.confirmMatch(id).then(() => renderReconcile());
      break;
    case 'rec-ignore':
      store.ignoreSynced(id).then(() => renderReconcile());
      break;
    case 'rec-match': {
      const sel = document.getElementById(`match-${id}`);
      if (sel && sel.value) store.matchManual(id, sel.value).then(() => renderReconcile());
      break;
    }
  }
});

document.addEventListener('change', (e) => {
  if (e.target.matches('[data-role]')) {
    store.updateMemberRole(e.target.dataset.household, e.target.dataset.user, e.target.value)
      .then(() => renderHouseholds());
  }
});

/* ---- boot ------------------------------------------------------------- */

navigate();
