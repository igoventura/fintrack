'use strict';

/* =========================================================================
 * Fintrack mock data + store
 *
 * This file is the *backend contract*. The `store` object below mirrors
 * `docs/assets/api.md` endpoint-for-endpoint, and the fixtures mirror
 * `docs/assets/database.md` / `docs/assets/domain-model.md` field-for-field.
 *
 * Money is ALWAYS integer minor units (cents). Negative = outflow.
 * ========================================================================= */

/* ---- helpers ---------------------------------------------------------- */

const uid = () => Math.random().toString(36).slice(2, 10);
const today = () => new Date().toISOString().slice(0, 10);
const clone = (o) => JSON.parse(JSON.stringify(o));

const CURRENCY_LOCALE = { BRL: 'pt-BR', USD: 'en-US', EUR: 'en-IE', GBP: 'en-GB', JPY: 'ja-JP' };
const CURRENCY_SYMBOL = { BRL: 'R$', USD: '$', EUR: '€', GBP: '£', JPY: '¥' };

// Minor units -> formatted display string. Integer math only (no float storage).
function money(cents, currency) {
  const cur = (currency || 'BRL').toUpperCase();
  const locale = CURRENCY_LOCALE[cur] || 'en-US';
  const symbol = CURRENCY_SYMBOL[cur] || cur + ' ';
  const value = cents / 100;
  const formatted = new Intl.NumberFormat(locale, {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(value);
  return symbol + ' ' + formatted;
}

/* ---- seed fixtures (cover every feature) ------------------------------ */

const seed = {
  user: { id: 'u1', email: 'igo@example.com', displayName: 'Igo' },
  users: [
    { id: 'u1', email: 'igo@example.com', displayName: 'Igo' },
    { id: 'u2', email: 'mara@example.com', displayName: 'Mara' },
  ],
  household: { id: 'h1', name: 'Casa' },
  households: [
    { id: 'h1', name: 'Casa', createdBy: 'u1' },
  ],
  memberships: [
    { householdId: 'h1', userId: 'u1', role: 'owner' },
    { householdId: 'h1', userId: 'u2', role: 'member' },
  ],
  accounts: [
    { id: 'a1', name: 'Checking', type: 'checking', currency: 'BRL', institution: 'Nubank',
      accountNumber: '•••• 1234', creditLimit: null, balance: 125000,
      ownerType: 'user', ownerUserId: 'u1', ownerHouseholdId: null,
      source: 'pluggy', pluggyAccountId: 'pa1', status: 'active' },
    { id: 'a2', name: 'Credit Card', type: 'credit_card', currency: 'BRL', institution: 'Nubank',
      accountNumber: '•••• 5678', creditLimit: 500000, balance: -80000,
      ownerType: 'user', ownerUserId: 'u1', ownerHouseholdId: null,
      source: 'manual', pluggyAccountId: null, status: 'active' },
    { id: 'a3', name: 'Joint Savings', type: 'savings', currency: 'BRL',
      institution: null, accountNumber: null, creditLimit: null, balance: 300000,
      ownerType: 'household', ownerUserId: null, ownerHouseholdId: 'h1',
      source: 'manual', pluggyAccountId: null, status: 'active' },
    { id: 'a4', name: 'US Savings', type: 'savings', currency: 'USD',
      institution: null, accountNumber: null, creditLimit: null, balance: 250000,
      ownerType: 'user', ownerUserId: 'u1', ownerHouseholdId: null,
      source: 'manual', pluggyAccountId: null, status: 'active' },
  ],
  categories: [
    { id: 'c1', name: 'Salary', parentId: null, ownerType: 'user', ownerUserId: 'u1', ownerHouseholdId: null },
    { id: 'c2', name: 'Groceries', parentId: null, ownerType: 'household', ownerUserId: null, ownerHouseholdId: 'h1' },
    { id: 'c3', name: 'Transport', parentId: null, ownerType: 'user', ownerUserId: 'u1', ownerHouseholdId: null },
    { id: 'c4', name: 'Dining', parentId: null, ownerType: 'household', ownerUserId: null, ownerHouseholdId: 'h1' },
  ],
  investments: [
    { id: 'v1', type: 'SECURITY', subtype: 'PGBL', name: 'ITAU Sandbox previdencia', code: null, isin: null,
      issuer: 'ITAU UNIBANCO ASSET MANAGEMENT LTDA', institution: 'Itaú', quantity: null,
      amount: 172042, balance: 1172042, currency: 'BRL', status: 'active',
      ownerType: 'user', ownerUserId: 'u1', ownerHouseholdId: null, source: 'pluggy', externalId: 'inv1' },
    { id: 'v2', type: 'SECURITY', subtype: 'RETIREMENT', name: 'Pluggy PREVIDENCIA', code: null, isin: null,
      issuer: 'Banco do Pluggy', institution: 'Pluggy', quantity: null,
      amount: 100000, balance: 135939, currency: 'BRL', status: 'active',
      ownerType: 'user', ownerUserId: 'u1', ownerHouseholdId: null, source: 'pluggy', externalId: 'inv2' },
    { id: 'v3', type: 'MUTUAL_FUND', subtype: 'INVESTMENT_FUND', name: 'Fondo de Investimento Premium', code: null, isin: null,
      issuer: null, institution: null, quantity: 3,
      amount: 150000, balance: 135939, currency: 'BRL', status: 'active',
      ownerType: 'user', ownerUserId: 'u1', ownerHouseholdId: null, source: 'pluggy', externalId: 'inv3' },
    { id: 'v4', type: 'FIXED_INCOME', subtype: 'CDB', name: 'CDR', code: null, isin: null,
      issuer: 'Banco do Pluggy', institution: null, quantity: null,
      amount: 200000, balance: 200000, currency: 'BRL', status: 'active',
      ownerType: 'user', ownerUserId: 'u1', ownerHouseholdId: null, source: 'pluggy', externalId: 'inv4' },
    { id: 'v5', type: 'ETF', subtype: 'ETF', name: 'ISUS11 STOCK', code: 'ISUS11', isin: '123456789',
      issuer: null, institution: null, quantity: 1,
      amount: 200000, balance: 200000, currency: 'BRL', status: 'active',
      ownerType: 'user', ownerUserId: 'u1', ownerHouseholdId: null, source: 'pluggy', externalId: 'inv5' },
    { id: 'v6', type: 'EQUITY', subtype: 'REAL_ESTATE_FUND', name: 'GGRC11', code: 'GGRC11', isin: 'BRGGRCCTF002',
      issuer: 'GGR COVEPI RENDA FDO INV IMOB', institution: null, quantity: 1,
      amount: 11840, balance: 11840, currency: 'BRL', status: 'active',
      ownerType: 'user', ownerUserId: 'u1', ownerHouseholdId: null, source: 'pluggy', externalId: 'inv6' },
  ],
  transactions: [
    { id: 't1', accountId: 'a1', amount: 500000, currency: 'BRL', date: '2026-11-28',
      description: 'Salary', categoryId: 'c1', type: 'income', status: 'posted',
      source: 'manual', externalId: null, note: null, tags: ['work'] },
    { id: 't2', accountId: 'a2', amount: -12000, currency: 'BRL', date: '2026-11-27',
      description: 'Supermarket', categoryId: 'c2', type: 'expense', status: 'posted',
      source: 'pluggy', externalId: 'px1', note: null, tags: [] },
    { id: 't3', accountId: 'a3', amount: -4500, currency: 'BRL', date: '2026-11-26',
      description: 'Bus pass', categoryId: 'c3', type: 'expense', status: 'posted',
      source: 'pluggy', externalId: 'px2', note: null, tags: [] },
    { id: 't4', accountId: 'a2', amount: -12000, currency: 'BRL', date: '2026-11-27',
      description: 'Supermarket', categoryId: 'c2', type: 'expense', status: 'posted',
      source: 'manual', externalId: null, note: 'typed by hand', tags: [] },
    { id: 't5', accountId: 'a2', amount: -8900, currency: 'BRL', date: '2026-11-25',
      description: 'Restaurant', categoryId: 'c4', type: 'expense', status: 'posted',
      source: 'pluggy', externalId: 'px3', note: null, tags: [] },
    { id: 't6', accountId: 'a3', amount: -4500, currency: 'BRL', date: '2026-11-26',
      description: 'Bus', categoryId: 'c3', type: 'expense', status: 'posted',
      source: 'manual', externalId: null, note: null, tags: [] },
  ],
  connections: [
    { id: 'conn1', pluggyItemId: 'item1', institutionName: 'Nubank', status: 'connected',
      lastSyncedAt: '2026-11-29T10:00:00Z' },
  ],
  matches: [
    { id: 'm1', manualTransactionId: 't4', syncedTransactionId: 't2', confidence: 0.9,
      method: 'amount_date', status: 'suggested' },
  ],
};

/* ---- mock "bank" import data for the connect screen ------------------- */

const INSTITUTIONS = {
  'Nubank': {
    accounts: [{ name: 'Nubank Checking', type: 'checking', currency: 'BRL' }],
    txns: [
      { amount: -5000, description: 'iFood', type: 'expense' },
      { amount: -3500, description: 'Uber', type: 'expense' },
    ],
  },
  'Banco Inter': {
    accounts: [{ name: 'Inter Checking', type: 'checking', currency: 'BRL' }],
    txns: [
      { amount: -6000, description: 'Academia', type: 'expense' },
      { amount: -2900, description: 'Farmácia', type: 'expense' },
    ],
  },
};

/* ---- persistence ------------------------------------------------------ */

let db = (() => {
  try {
    const raw = localStorage.getItem('fintrack-mock');
    if (raw) return JSON.parse(raw);
  } catch (_) { /* ignore corrupt storage */ }
  return clone(seed);
})();

const save = () => {
  try { localStorage.setItem('fintrack-mock', JSON.stringify(db)); }
  catch (_) { /* storage may be unavailable */ }
};

const restoredSession = (() => {
  try { return JSON.parse(localStorage.getItem('fintrack-session') || 'null'); }
  catch (_) { return null; }
})();

/* ---- simulated latency ------------------------------------------------ */

const LATENCY = 160;
const delay = (fn) => (...args) =>
  new Promise((res) => setTimeout(() => res(fn(...args)), LATENCY));

/* ---- query helpers ---------------------------------------------------- */

const meUserId = () => (store.session && store.session.id) || db.user.id;

// tenant scoping (personal vs household). `scope` = { ownerType: 'user'|'household', ownerId }.
const ownerIdOf = (o) => (o.ownerType === 'user' ? o.ownerUserId : o.ownerHouseholdId);
const matchesScope = (o, scope) => {
  if (!scope) return true;
  return o.ownerType === scope.ownerType && ownerIdOf(o) === scope.ownerId;
};

function filterTxs(txs, q = {}) {
  let out = txs.slice();
  if (q.scope) {
    const ids = new Set(db.accounts.filter((a) => matchesScope(a, q.scope)).map((a) => a.id));
    out = out.filter((t) => ids.has(t.accountId));
  }
  if (q.accountId) out = out.filter((t) => t.accountId === q.accountId);
  if (q.from) out = out.filter((t) => t.date >= q.from);
  if (q.to) out = out.filter((t) => t.date <= q.to);
  if (q.categoryId) out = out.filter((t) => t.categoryId === q.categoryId);
  if (q.type) out = out.filter((t) => t.type === q.type);
  if (q.status) out = out.filter((t) => t.status === q.status);
  if (q.search) {
    const s = String(q.search).toLowerCase();
    out = out.filter((t) => (t.description || '').toLowerCase().includes(s) || (t.note || '').toLowerCase().includes(s));
  }
  out.sort((a, b) => b.date.localeCompare(a.date) || (a.id < b.id ? 1 : -1));
  const total = out.length;
  const limit = q.limit == null ? 50 : q.limit;
  const offset = q.offset == null ? 0 : q.offset;
  return { data: out.slice(offset, offset + limit), meta: { limit, offset, total } };
}

function importSynced(institution, n = 2) {
  const spec = INSTITUTIONS[institution] || INSTITUTIONS.Nubank;
  let account = db.accounts.find((a) => a.source === 'pluggy' && a.institution === institution);
  let accountId;
  if (account) {
    accountId = account.id;
  } else {
    account = {
      id: uid(),
      name: spec.accounts[0].name,
      type: spec.accounts[0].type,
      currency: spec.accounts[0].currency,
      institution,
      accountNumber: null,
      creditLimit: null,
      balance: 0,
      ownerType: 'user',
      ownerUserId: meUserId(),
      ownerHouseholdId: null,
      source: 'pluggy',
      pluggyAccountId: uid(),
      status: 'active',
    };
    db.accounts.push(account);
    accountId = account.id;
  }
  const base = new Date();
  spec.txns.slice(0, n).forEach((t, i) => {
    const d = new Date(base);
    d.setDate(base.getDate() - i);
    db.transactions.push({
      id: uid(),
      accountId,
      amount: t.amount,
      currency: spec.accounts[0].currency,
      date: d.toISOString().slice(0, 10),
      description: t.description,
      categoryId: null,
      type: t.type,
      status: 'posted',
      source: 'pluggy',
      externalId: uid(),
      note: null,
      tags: [],
    });
  });
}

/* ---- the store (backend contract) ------------------------------------- */

const store = {
  session: restoredSession,

  // auth
  me: delay(() => db.user),

  // connections  ->  /api/v1/connections
  listConnections: delay(() => ({ data: db.connections })),
  createConnection: delay(({ institution = 'Nubank' } = {}) => {
    const conn = {
      id: uid(),
      pluggyItemId: uid(),
      institutionName: institution,
      status: 'connected',
      lastSyncedAt: new Date().toISOString(),
    };
    db.connections.push(conn);
    importSynced(institution);
    save();
    return conn;
  }),
  syncConnection: delay((id) => {
    const c = db.connections.find((x) => x.id === id);
    if (!c) return null;
    c.status = 'syncing';
    save();
    c.status = 'connected';
    c.lastSyncedAt = new Date().toISOString();
    importSynced(c.institutionName, 1);
    save();
    return c;
  }),

  // accounts  ->  /api/v1/accounts
  listAccounts: delay((scope) => ({ data: db.accounts.filter((a) => matchesScope(a, scope)) })),
  getAccount: delay((id) => db.accounts.find((a) => a.id === id) || null),
  createAccount: delay((input) => {
    const a = { id: uid(), pluggyAccountId: null, ...input };
    db.accounts.push(a);
    save();
    return a;
  }),
  updateAccount: delay((id, patch) => {
    const a = db.accounts.find((x) => x.id === id);
    if (a) Object.assign(a, patch);
    save();
    return a;
  }),
  deleteAccount: delay((id) => {
    db.accounts = db.accounts.filter((a) => a.id !== id);
    db.transactions = db.transactions.filter((t) => t.accountId !== id);
    save();
  }),

  // transactions  ->  /api/v1/transactions
  listTransactions: delay((q = {}) => filterTxs(db.transactions, q)),
  getTransaction: delay((id) => db.transactions.find((t) => t.id === id) || null),
  createTransaction: delay((input) => {
    const acct = db.accounts.find((a) => a.id === input.accountId);
    const t = {
      id: uid(),
      accountId: input.accountId,
      amount: input.amount,
      currency: input.currency || (acct && acct.currency) || 'BRL',
      date: input.date || today(),
      description: input.description || '',
      categoryId: input.categoryId || null,
      type: input.type || 'expense',
      status: input.status || 'posted',
      source: 'manual',
      externalId: null,
      note: input.note || null,
      tags: input.tags || [],
    };
    db.transactions.push(t);
    save();
    return t;
  }),
  updateTransaction: delay((id, patch) => {
    const t = db.transactions.find((x) => x.id === id);
    if (t) Object.assign(t, patch);
    save();
    return t;
  }),
  deleteTransaction: delay((id) => {
    db.transactions = db.transactions.filter((t) => t.id !== id);
    save();
  }),

  // categories  ->  /api/v1/categories
  listCategories: delay((scope) => ({ data: db.categories.filter((c) => matchesScope(c, scope)) })),
  createCategory: delay((input) => {
    const c = { id: uid(), parentId: null, ...input };
    db.categories.push(c);
    save();
    return c;
  }),
  updateCategory: delay((id, patch) => {
    const c = db.categories.find((x) => x.id === id);
    if (c) Object.assign(c, patch);
    save();
    return c;
  }),
  deleteCategory: delay((id) => {
    db.categories = db.categories.filter((c) => c.id !== id);
    db.transactions.forEach((t) => { if (t.categoryId === id) t.categoryId = null; });
    save();
  }),

  // investments  ->  /api/v1/investments  (read-only; synced from Pluggy)
  listInvestments: delay((scope) => ({
    data: db.investments.filter((inv) => matchesScope(inv, scope)),
  })),

  // households & memberships  ->  /api/v1/households
  listHouseholds: delay(() => ({ data: db.households })),
  getHousehold: delay((id) => db.households.find((h) => h.id === id) || null),
  createHousehold: delay((name) => {
    const h = { id: uid(), name, createdBy: meUserId() };
    db.households.push(h);
    db.memberships.push({ householdId: h.id, userId: meUserId(), role: 'owner' });
    save();
    return h;
  }),
  listMemberships: delay((householdId) => ({
    data: db.memberships
      .filter((m) => m.householdId === householdId)
      .map((m) => ({ ...m, user: db.users.find((u) => u.id === m.userId) || null })),
  })),
  addMember: delay((householdId, { email, role = 'member' }) => {
    let u = db.users.find((x) => x.email === email);
    if (!u) {
      u = { id: uid(), email, displayName: email.split('@')[0] };
      db.users.push(u);
    }
    if (db.memberships.some((m) => m.householdId === householdId && m.userId === u.id)) return null;
    const m = { householdId, userId: u.id, role };
    db.memberships.push(m);
    save();
    return m;
  }),
  removeMember: delay((householdId, userId) => {
    db.memberships = db.memberships.filter(
      (m) => !(m.householdId === householdId && m.userId === userId)
    );
    save();
  }),
  updateMemberRole: delay((householdId, userId, role) => {
    const m = db.memberships.find((x) => x.householdId === householdId && x.userId === userId);
    if (m) m.role = role;
    save();
    return m;
  }),

  // reconciliation  ->  /api/v1/reconcile/*
  listSuggestions: delay(() => ({
    data: db.matches
      .filter((m) => m.status === 'suggested')
      .map((m) => ({
        ...m,
        manual: db.transactions.find((t) => t.id === m.manualTransactionId) || null,
        synced: db.transactions.find((t) => t.id === m.syncedTransactionId) || null,
      }))
      .filter((m) => m.manual && m.synced),
  })),
  listMatched: delay(() => ({
    data: db.matches
      .filter((m) => m.status === 'matched')
      .map((m) => ({
        ...m,
        manual: db.transactions.find((t) => t.id === m.manualTransactionId) || null,
        synced: db.transactions.find((t) => t.id === m.syncedTransactionId) || null,
      }))
      .filter((m) => m.manual && m.synced),
  })),
  listUnmatched: delay(() => {
    const referenced = new Set(db.matches.map((m) => m.syncedTransactionId));
    return {
      data: db.transactions.filter((t) => t.source === 'pluggy' && !referenced.has(t.id)),
    };
  }),
  confirmMatch: delay((id) => {
    const m = db.matches.find((x) => x.id === id);
    if (m) { m.status = 'matched'; save(); }
    return m;
  }),
  ignoreSynced: delay((syncedTransactionId) => {
    db.matches = db.matches.filter((m) => m.syncedTransactionId !== syncedTransactionId);
    db.matches.push({
      id: uid(),
      manualTransactionId: null,
      syncedTransactionId,
      confidence: 0,
      method: 'manual',
      status: 'ignored',
    });
    save();
  }),
  matchManual: delay((syncedTransactionId, manualTransactionId) => {
    db.matches = db.matches.filter((m) => m.syncedTransactionId !== syncedTransactionId);
    db.matches.push({
      id: uid(),
      manualTransactionId,
      syncedTransactionId,
      confidence: 1.0,
      method: 'manual',
      status: 'matched',
    });
    save();
  }),
};
