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
      accountNumber: '•••• 1234', creditLimit: null, creditCard: null, balance: 125000,
      ownerType: 'user', ownerUserId: 'u1', ownerHouseholdId: null,
      source: 'synced', externalAccountId: 'pa1', connectionId: 'conn1', status: 'active' },
    { id: 'a2', name: 'Credit Card', type: 'credit_card', currency: 'BRL', institution: 'Nubank',
      accountNumber: '•••• 5678', creditLimit: 500000, creditCard: null, statementCloseDay: null, balance: -80000,
      ownerType: 'user', ownerUserId: 'u1', ownerHouseholdId: null,
      source: 'manual', externalAccountId: null, connectionId: null, status: 'active' },
    { id: 'a3', name: 'Joint Savings', type: 'savings', currency: 'BRL',
      institution: null, accountNumber: null, creditLimit: null, creditCard: null, balance: 300000,
      ownerType: 'household', ownerUserId: null, ownerHouseholdId: 'h1',
      source: 'manual', externalAccountId: null, connectionId: null, status: 'active' },
    { id: 'a4', name: 'US Savings', type: 'savings', currency: 'USD',
      institution: null, accountNumber: null, creditLimit: null, creditCard: null, balance: 250000,
      ownerType: 'user', ownerUserId: 'u1', ownerHouseholdId: null,
      source: 'manual', externalAccountId: null, connectionId: null, status: 'active' },
    { id: 'a5', name: 'Nubank Mastercard', type: 'credit_card', currency: 'BRL', institution: 'Nubank',
      accountNumber: '•••• 9012', creditLimit: 800000, statementCloseDay: 3, balance: -45000,
      creditCard: {
        brand: 'MASTERCARD', level: 'PLATINUM', limit: 800000, availableLimit: 755000,
        dueDate: '2026-12-10', closeDate: '2026-12-03', minimumPayment: 9000,
      },
      ownerType: 'user', ownerUserId: 'u1', ownerHouseholdId: null,
      source: 'synced', externalAccountId: 'pa2', connectionId: 'conn1', status: 'active' },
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
      ownerType: 'user', ownerUserId: 'u1', ownerHouseholdId: null, source: 'synced', externalId: 'inv1',
      connectionId: 'conn1' },
    { id: 'v2', type: 'SECURITY', subtype: 'RETIREMENT', name: 'Aurora Previdencia', code: null, isin: null,
      issuer: 'Banco Aurora', institution: 'Aurora', quantity: null,
      amount: 100000, balance: 135939, currency: 'BRL', status: 'active',
      ownerType: 'user', ownerUserId: 'u1', ownerHouseholdId: null, source: 'synced', externalId: 'inv2',
      connectionId: 'conn1' },
    { id: 'v3', type: 'MUTUAL_FUND', subtype: 'INVESTMENT_FUND', name: 'Fondo de Investimento Premium', code: null, isin: null,
      issuer: null, institution: null, quantity: 3,
      amount: 150000, balance: 135939, currency: 'BRL', status: 'active',
      ownerType: 'user', ownerUserId: 'u1', ownerHouseholdId: null, source: 'synced', externalId: 'inv3',
      connectionId: 'conn1' },
    { id: 'v4', type: 'FIXED_INCOME', subtype: 'CDB', name: 'CDR', code: null, isin: null,
      issuer: 'Banco Aurora', institution: null, quantity: null,
      amount: 200000, balance: 200000, currency: 'BRL', status: 'active',
      ownerType: 'user', ownerUserId: 'u1', ownerHouseholdId: null, source: 'synced', externalId: 'inv4',
      connectionId: 'conn1' },
    { id: 'v5', type: 'ETF', subtype: 'ETF', name: 'ISUS11 STOCK', code: 'ISUS11', isin: '123456789',
      issuer: null, institution: null, quantity: 1,
      amount: 200000, balance: 200000, currency: 'BRL', status: 'active',
      ownerType: 'user', ownerUserId: 'u1', ownerHouseholdId: null, source: 'synced', externalId: 'inv5',
      connectionId: 'conn1' },
    { id: 'v6', type: 'EQUITY', subtype: 'REAL_ESTATE_FUND', name: 'GGRC11', code: 'GGRC11', isin: 'BRGGRCCTF002',
      issuer: 'GGR COVEPI RENDA FDO INV IMOB', institution: null, quantity: 1,
      amount: 11840, balance: 11840, currency: 'BRL', status: 'active',
      ownerType: 'user', ownerUserId: 'u1', ownerHouseholdId: null, source: 'synced', externalId: 'inv6',
      connectionId: 'conn1' },
  ],
  transactions: [
    { id: 't1', accountId: 'a1', amount: 500000, currency: 'BRL', date: '2026-11-28',
      description: 'Salary', categoryId: 'c1', type: 'income', status: 'posted',
      source: 'manual', externalId: null, postedAt: '2026-11-28T09:00:00Z', createdBy: 'u1',
      installment: null, note: null, tags: ['work'] },
    { id: 't2', accountId: 'a2', amount: -12000, currency: 'BRL', date: '2026-11-27',
      description: 'Supermarket', categoryId: 'c2', type: 'expense', status: 'posted',
      source: 'synced', externalId: 'px1', postedAt: '2026-11-27T18:00:00Z', createdBy: null,
      installment: null, note: null, tags: [] },
    { id: 't3', accountId: 'a3', amount: -4500, currency: 'BRL', date: '2026-11-26',
      description: 'Bus pass', categoryId: 'c3', type: 'expense', status: 'posted',
      source: 'synced', externalId: 'px2', postedAt: '2026-11-26T08:00:00Z', createdBy: null,
      installment: null, note: null, tags: [] },
    { id: 't4', accountId: 'a2', amount: -12000, currency: 'BRL', date: '2026-11-27',
      description: 'Supermarket', categoryId: 'c2', type: 'expense', status: 'posted',
      source: 'manual', externalId: null, postedAt: '2026-11-27T12:00:00Z', createdBy: 'u1',
      installment: null, note: 'typed by hand', tags: [] },
    { id: 't5', accountId: 'a2', amount: -8900, currency: 'BRL', date: '2026-11-25',
      description: 'Restaurant', categoryId: 'c4', type: 'expense', status: 'posted',
      source: 'synced', externalId: 'px3', postedAt: '2026-11-25T22:00:00Z', createdBy: null,
      installment: null, note: null, tags: [] },
    { id: 't6', accountId: 'a3', amount: -4500, currency: 'BRL', date: '2026-11-26',
      description: 'Bus', categoryId: 'c3', type: 'expense', status: 'posted',
      source: 'manual', externalId: null, postedAt: '2026-11-26T07:30:00Z', createdBy: 'u1',
      installment: null, note: null, tags: [] },
    { id: 't7', accountId: 'a1', amount: -180000, currency: 'BRL', date: '2026-12-05',
      description: 'Rent (scheduled)', categoryId: null, type: 'expense', status: 'scheduled',
      source: 'manual', externalId: null, postedAt: null, createdBy: 'u1',
      installment: null, note: 'upcoming', tags: ['home'] },
    { id: 't8', accountId: 'a5', amount: -12000, currency: 'BRL', date: '2026-11-27',
      description: 'Laptop', categoryId: null, type: 'expense', status: 'posted',
      source: 'synced', externalId: 'px4', postedAt: '2026-11-27T10:00:00Z', createdBy: null,
      installment: { number: 3, total: 12, totalAmount: 144000, groupId: 'buy-laptop', billId: 'bill-1' },
      note: null, tags: [] },
    { id: 't9', accountId: 'a1', amount: -50000, currency: 'BRL', date: '2026-11-20',
      description: 'Pay credit card', categoryId: null, type: 'transfer', status: 'posted',
      source: 'manual', externalId: null, postedAt: '2026-11-20T12:00:00Z', createdBy: 'u1',
      installment: null, note: null, tags: [] },
    { id: 't10', accountId: 'a2', amount: 50000, currency: 'BRL', date: '2026-11-20',
      description: 'Payment from checking', categoryId: null, type: 'transfer', status: 'posted',
      source: 'manual', externalId: null, postedAt: '2026-11-20T12:00:00Z', createdBy: 'u1',
      installment: null, note: null, tags: [] },
  ],
  transfers: [
    { id: 'tr1', fromTransactionId: 't9', toTransactionId: 't10', amount: 50000,
      currency: 'BRL', date: '2026-11-20', description: 'Pay credit card' },
  ],
  connections: [
    { id: 'conn1', externalItemId: 'item1', institutionName: 'Nubank', status: 'connected',
      lastSyncedAt: '2026-11-29T10:00:00Z', disconnectedAt: null,
      ownerType: 'user', ownerUserId: 'u1', ownerHouseholdId: null },
  ],
  matches: [
    { id: 'm1', manualTransactionId: 't4', syncedTransactionId: 't2', confidence: 0.9,
      method: 'amount_date', status: 'suggested' },
  ],
};

/* ---- mock "bank" import data for the connect screen ------------------- */

const INSTITUTIONS = {
  'Nubank': {
    accounts: [
      { name: 'Nubank Checking', type: 'checking', currency: 'BRL', creditLimit: null, creditCard: null },
      { name: 'Nubank Card', type: 'credit_card', currency: 'BRL', creditLimit: 600000,
        creditCard: { brand: 'MASTERCARD', level: 'GOLD', limit: 600000, availableLimit: 540000,
          dueDate: '2026-12-10', closeDate: '2026-12-03', minimumPayment: 7000 } },
    ],
    txns: [
      { accountIndex: 0, amount: -5000, description: 'iFood', type: 'expense' },
      { accountIndex: 1, amount: -9000, description: 'Streaming 2/6', type: 'expense',
        installment: { number: 2, total: 6, totalAmount: 54000, groupId: 'buy-stream', billId: 'bill-2' } },
      { accountIndex: 0, amount: -3500, description: 'Uber', type: 'expense' },
      { accountIndex: 0, amount: -12000, description: 'Electric bill (scheduled)', type: 'expense',
        status: 'scheduled', daysAhead: 7 },
    ],
  },
  'Banco Inter': {
    accounts: [{ name: 'Inter Checking', type: 'checking', currency: 'BRL', creditLimit: null, creditCard: null }],
    txns: [
      { accountIndex: 0, amount: -6000, description: 'Academia', type: 'expense' },
      { accountIndex: 0, amount: -2900, description: 'Farmácia', type: 'expense' },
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
  if (q.accountIds && q.accountIds.length > 0) {
    const set = new Set(q.accountIds);
    out = out.filter((t) => set.has(t.accountId));
  }
  if (q.from) out = out.filter((t) => t.date >= q.from);
  if (q.to) out = out.filter((t) => t.date <= q.to);
  if (q.categoryId) out = out.filter((t) => t.categoryId === q.categoryId);
  if (q.categoryIds && q.categoryIds.length > 0) {
    const set = new Set(q.categoryIds);
    out = out.filter((t) => t.categoryId && set.has(t.categoryId));
  }
  if (q.tags && q.tags.length > 0) {
    const set = new Set(q.tags);
    out = out.filter((t) => (t.tags || []).some((tag) => set.has(tag)));
  }
  if (q.type) out = out.filter((t) => t.type === q.type);
  if (q.status) out = out.filter((t) => t.status === q.status);
  else if (!q.includeScheduled) out = out.filter((t) => t.status !== 'scheduled');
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

function importSynced(institution, n = 2, conn = null) {
  const spec = INSTITUTIONS[institution] || INSTITUTIONS.Nubank;
  const connectionId = conn ? conn.id : null;
  const ownerType = conn ? conn.ownerType : 'user';
  const ownerUserId = conn ? conn.ownerUserId : meUserId();
  const ownerHouseholdId = conn ? conn.ownerHouseholdId : null;

  // ensure every account in the institution exists (idempotent by name + institution)
  const accountIds = spec.accounts.map((sa) => {
    let account = db.accounts.find(
      (a) => a.source === 'synced' && a.institution === institution && a.name === sa.name
    );
    if (!account) {
      account = {
        id: uid(),
        name: sa.name,
        type: sa.type,
        currency: sa.currency,
        institution,
        accountNumber: null,
        creditLimit: sa.creditLimit || null,
        creditCard: sa.creditCard || null,
        balance: 0,
        ownerType,
        ownerUserId,
        ownerHouseholdId,
        source: 'synced',
        externalAccountId: uid(),
        connectionId,
        status: 'active',
      };
      db.accounts.push(account);
    } else if (connectionId) {
      account.connectionId = connectionId;
    }
    return account.id;
  });

  const base = new Date();
  spec.txns.slice(0, n).forEach((t, i) => {
    const account = spec.accounts[t.accountIndex || 0] || spec.accounts[0];
    const accountId = accountIds[t.accountIndex || 0];
    const d = new Date(base);
    d.setDate(base.getDate() + (t.daysAhead != null ? t.daysAhead : -i));
    const status = t.status || 'posted';
    db.transactions.push({
      id: uid(),
      accountId,
      amount: t.amount,
      currency: account.currency,
      date: d.toISOString().slice(0, 10),
      description: t.description,
      categoryId: null,
      type: t.type,
      status,
      source: 'synced',
      externalId: uid(),
      postedAt: status === 'posted' ? new Date().toISOString() : null,
      createdBy: null,
      installment: t.installment || null,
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
  createConnection: delay(({ institution = 'Nubank', ownerType = 'user', ownerId } = {}) => {
    const conn = {
      id: uid(),
      externalItemId: uid(),
      institutionName: institution,
      status: 'connected',
      lastSyncedAt: new Date().toISOString(),
      disconnectedAt: null,
      ownerType,
      ownerUserId: ownerType === 'user' ? (ownerId || meUserId()) : null,
      ownerHouseholdId: ownerType === 'household' ? ownerId : null,
    };
    db.connections.push(conn);
    importSynced(institution, 3, conn);
    save();
    return conn;
  }),
  syncConnection: delay((id) => {
    const c = db.connections.find((x) => x.id === id);
    if (!c || c.status === 'disconnected') return null;
    c.status = 'syncing';
    save();
    c.status = 'connected';
    c.lastSyncedAt = new Date().toISOString();
    importSynced(c.institutionName, 1, c);
    save();
    return c;
  }),
  disconnectConnection: delay((id) => {
    const c = db.connections.find((x) => x.id === id);
    if (!c) return null;
    c.status = 'disconnected';
    c.disconnectedAt = new Date().toISOString();
    save();
    return c;
  }),

  // accounts  ->  /api/v1/accounts
  listAccounts: delay((scope) => ({ data: db.accounts.filter((a) => matchesScope(a, scope)) })),
  getAccount: delay((id) => db.accounts.find((a) => a.id === id) || null),
  createAccount: delay((input) => {
    const a = {
      id: uid(),
      source: 'manual',
      externalAccountId: null,
      connectionId: null,
      creditCard: null,
      status: 'active',
      ...input,
    };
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
    // cascade: drop the account, its transactions, and any transfer pairs touching it
    const doomed = new Set(db.transactions.filter((t) => t.accountId === id).map((t) => t.id));
    db.transfers = db.transfers.filter((tr) => {
      if (doomed.has(tr.fromTransactionId) || doomed.has(tr.toTransactionId)) {
        doomed.add(tr.fromTransactionId);
        doomed.add(tr.toTransactionId);
        return false;
      }
      return true;
    });
    db.accounts = db.accounts.filter((a) => a.id !== id);
    db.transactions = db.transactions.filter((t) => !doomed.has(t.id));
    save();
  }),

  // transactions  ->  /api/v1/transactions
  listTransactions: delay((q = {}) => filterTxs(db.transactions, q)),
  listTransactionTags: delay((scope) => {
    const ids = scope ? new Set(db.accounts.filter((a) => matchesScope(a, scope)).map((a) => a.id)) : null;
    const set = new Set();
    for (const t of db.transactions) {
      if (ids && !ids.has(t.accountId)) continue;
      for (const tag of t.tags || []) set.add(tag);
    }
    return { data: Array.from(set).sort() };
  }),
  getTransaction: delay((id) => db.transactions.find((t) => t.id === id) || null),
  createTransaction: delay((input) => {
    const acct = db.accounts.find((a) => a.id === input.accountId);
    const status = input.status || 'posted';
    const t = {
      id: uid(),
      accountId: input.accountId,
      amount: input.amount,
      currency: (acct && acct.currency) || 'BRL',
      date: input.date || today(),
      description: input.description || '',
      categoryId: input.categoryId || null,
      type: input.type || 'expense',
      status,
      source: 'manual',
      externalId: null,
      postedAt: status === 'posted' ? new Date().toISOString() : null,
      createdBy: meUserId(),
      installment: null,
      note: input.note || null,
      tags: input.tags || [],
    };
    db.transactions.push(t);
    save();
    return t;
  }),
  updateTransaction: delay((id, patch) => {
    const t = db.transactions.find((x) => x.id === id);
    if (t) {
      Object.assign(t, patch);
      if (t.status === 'posted' && !t.postedAt) t.postedAt = new Date().toISOString();
      if (t.status === 'scheduled') t.postedAt = null;
    }
    save();
    return t;
  }),
  deleteTransaction: delay((id) => {
    db.transactions = db.transactions.filter((t) => t.id !== id);
    save();
  }),

  // transfers  ->  /api/v1/transfers
  listTransfers: delay(() => ({ data: db.transfers })),
  createTransfer: delay(({ fromAccountId, toAccountId, amount, date, description } = {}) => {
    const from = db.accounts.find((a) => a.id === fromAccountId);
    const to = db.accounts.find((a) => a.id === toAccountId);
    if (!from || !to || from.id === to.id || from.currency !== to.currency) return null;
    const value = Math.abs(amount);
    const day = date || today();
    const out = {
      id: uid(), accountId: from.id, amount: -value, currency: from.currency, date: day,
      description: description || 'Transfer', categoryId: null, type: 'transfer', status: 'posted',
      source: 'manual', externalId: null, postedAt: new Date().toISOString(), createdBy: meUserId(),
      installment: null, note: null, tags: [],
    };
    const inn = {
      id: uid(), accountId: to.id, amount: value, currency: to.currency, date: day,
      description: description || 'Transfer', categoryId: null, type: 'transfer', status: 'posted',
      source: 'manual', externalId: null, postedAt: new Date().toISOString(), createdBy: meUserId(),
      installment: null, note: null, tags: [],
    };
    const transfer = {
      id: uid(), fromTransactionId: out.id, toTransactionId: inn.id, amount: value,
      currency: from.currency, date: day, description: description || 'Transfer',
    };
    db.transactions.push(out, inn);
    db.transfers.push(transfer);
    save();
    return transfer;
  }),
  deleteTransfer: delay((id) => {
    const tr = db.transfers.find((x) => x.id === id);
    if (!tr) return null;
    db.transactions = db.transactions.filter(
      (t) => t.id !== tr.fromTransactionId && t.id !== tr.toTransactionId
    );
    db.transfers = db.transfers.filter((x) => x.id !== id);
    save();
    return tr;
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

  // investments  ->  /api/v1/investments  (read-only; synced from connected accounts)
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
      data: db.transactions.filter((t) =>
        t.source === 'synced' &&
        t.status !== 'scheduled' &&
        t.type !== 'transfer' &&
        !referenced.has(t.id)
      ),
    };
  }),
  listIgnored: delay(() => ({
    data: db.matches
      .filter((m) => m.status === 'ignored')
      .map((m) => ({
        ...m,
        synced: db.transactions.find((t) => t.id === m.syncedTransactionId) || null,
      }))
      .filter((m) => m.synced),
  })),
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
  unignoreSynced: delay((syncedTransactionId) => {
    db.matches = db.matches.filter(
      (m) => !(m.syncedTransactionId === syncedTransactionId && m.status === 'ignored')
    );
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
