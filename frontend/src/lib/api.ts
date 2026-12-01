// Thin API client. The browser only calls /api/*; the Vite dev proxy (and any
// reverse proxy in deploy) forwards it to the Go backend.
// Error shape follows docs/assets/api.md: { "error": { "code", "message" } }.

import { supabase } from './supabase'

export const API_BASE = import.meta.env.VITE_API_BASE ?? '/api'

interface ErrorEnvelope {
  error?: { code?: string; message?: string }
}

export class ApiError extends Error {
  code: string
  status: number

  constructor(message: string, code: string, status: number) {
    super(message)
    this.name = 'ApiError'
    this.code = code
    this.status = status
  }
}

function parseError(raw: string, status: number): ApiError {
  try {
    const body = JSON.parse(raw) as ErrorEnvelope
    return new ApiError(
      body.error?.message ?? `request failed with status ${status}`,
      body.error?.code ?? 'UNKNOWN',
      status,
    )
  } catch {
    return new ApiError(`request failed with status ${status}`, 'UNKNOWN', status)
  }
}

async function authHeaders(): Promise<Record<string, string>> {
  const { data } = await supabase.auth.getSession()
  const token = data.session?.access_token
  return token ? { Authorization: `Bearer ${token}` } : {}
}

export async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const response = await fetch(`${API_BASE}${path}`, {
    ...init,
    headers: {
      Accept: 'application/json',
      ...(init.body ? { 'Content-Type': 'application/json' } : {}),
      ...(await authHeaders()),
      ...init.headers,
    },
  })

  const raw = await response.text()

  if (!response.ok) {
    throw parseError(raw, response.status)
  }

  return (raw ? JSON.parse(raw) : undefined) as T
}

export interface HealthResponse {
  status: string
  service: string
  time: string
  uptime: string
}

export interface User {
  id: string
  email: string
  displayName: string
}

export type AccountType = 'checking' | 'savings' | 'credit_card' | 'cash' | 'investment' | 'other'

export type AccountStatus = 'active' | 'closed' | 'archived'

export interface CreditCard {
  brand: string | null
  level: string | null
  limit: number | null
  availableLimit: number | null
  dueDate: string | null
  closeDate: string | null
  minimumPayment: number | null
}

export interface Account {
  id: string
  name: string
  type: AccountType
  currency: string
  institution: string | null
  accountNumber: string | null
  creditLimit: number | null
  creditCard: CreditCard | null
  statementCloseDay: number | null
  balance: number
  ownerType: 'user' | 'household'
  ownerUserId: string | null
  ownerHouseholdId: string | null
  source: 'manual' | 'synced'
  externalAccountId: string | null
  connectionId: string | null
  status: AccountStatus
}

export type OwnerType = 'user' | 'household'

export interface OwnerScopeQuery {
  ownerType?: OwnerType
  ownerId?: string
}

export type HouseholdRole = 'owner' | 'admin' | 'member'

export interface Household {
  id: string
  name: string
  createdBy: string
  role?: HouseholdRole
}

export interface HouseholdMember {
  householdId: string
  userId: string
  role: HouseholdRole
  user: User
}

export interface AccountInput {
  name: string
  type: AccountType
  currency: string
  institution?: string | null
  accountNumber?: string | null
  creditLimit?: number | null
  statementCloseDay?: number | null
  balance?: number
  ownerType?: OwnerType
  ownerUserId?: string | null
  ownerHouseholdId?: string | null
}

export interface Page<T> {
  data: T[]
  meta: { limit: number; offset: number; total: number }
}

export type TxType = 'income' | 'expense' | 'transfer'

export type TxStatus = 'pending' | 'posted' | 'scheduled'

export type TxSource = 'manual' | 'synced' | 'system'

export interface Installment {
  number: number
  total: number
  totalAmount: number | null
  groupId: string | null
  billId: string | null
}

export interface Transaction {
  id: string
  accountId: string
  amount: number
  currency: string
  date: string
  description: string | null
  categoryId: string | null
  type: TxType
  status: TxStatus
  source: TxSource
  externalId: string | null
  postedAt: string | null
  createdBy: string | null
  installment: Installment | null
  note: string | null
  tags: string[]
  transferId: string | null
}

export interface TxInput {
  accountId: string
  amount: number
  currency?: string
  date: string
  description?: string | null
  categoryId?: string | null
  type: 'income' | 'expense'
  status?: TxStatus
  note?: string | null
  tags?: string[]
}

export interface TxQuery {
  ownerType?: 'user' | 'household'
  ownerId?: string
  accountId?: string
  accountIds?: string[]
  from?: string
  to?: string
  categoryId?: string
  categoryIds?: string[]
  tags?: string[]
  type?: TxType
  status?: TxStatus
  search?: string
  includeScheduled?: boolean
  limit?: number
  offset?: number
}

export interface Category {
  id: string
  name: string
  parentId: string | null
  ownerType: 'user' | 'household'
  ownerUserId: string | null
  ownerHouseholdId: string | null
}

export interface CategoryInput {
  name: string
  parentId?: string | null
  ownerType?: OwnerType
  ownerUserId?: string | null
  ownerHouseholdId?: string | null
}

export interface Transfer {
  id: string
  fromTransactionId: string
  toTransactionId: string
  amount: number
  currency: string
  date: string
  description: string | null
}

export interface TransferInput {
  fromAccountId: string
  toAccountId: string
  amount: number
  currency?: string
  date: string
  description?: string | null
}

export type ConnectionStatus = 'connected' | 'syncing' | 'error' | 'disconnected'

export interface Connection {
  id: string
  provider: string
  externalItemId: string
  institutionName: string | null
  ownerType: OwnerType
  ownerUserId: string | null
  ownerHouseholdId: string | null
  status: ConnectionStatus
  lastSyncedAt: string | null
  disconnectedAt: string | null
}

export interface ConnectToken {
  provider: string
  accessToken: string
  widgetUrl: string
}

export interface SyncResult {
  accounts: number
  transactions: number
  investments: number
}

export interface ConnectionInput {
  externalItemId: string
  institutionName?: string | null
  ownerType?: OwnerType
  ownerUserId?: string | null
  ownerHouseholdId?: string | null
}

export type InvestmentType =
  'SECURITY' | 'MUTUAL_FUND' | 'FIXED_INCOME' | 'ETF' | 'EQUITY' | 'OTHER'

export interface Investment {
  id: string
  type: InvestmentType
  subtype: string | null
  name: string
  code: string | null
  isin: string | null
  issuer: string | null
  institution: string | null
  quantity: number | null
  amount: number
  balance: number
  currency: string
  status: 'active' | 'redeemed'
  ownerType: OwnerType
  ownerUserId: string | null
  ownerHouseholdId: string | null
  source: 'synced' | 'manual'
  externalId: string | null
  connectionId: string | null
}

export type ReconcileStatus = 'matched' | 'suggested' | 'ignored'
export type ReconcileMethod = 'external_id' | 'amount_date' | 'description' | 'manual'

export interface ReconciliationMatch {
  id: string
  manualTransactionId: string | null
  syncedTransactionId: string
  confidence: number
  method: ReconcileMethod
  status: ReconcileStatus
  manual: Transaction | null
  synced: Transaction | null
}

function toQueryString<T extends object>(params: T): string {
  const search = new URLSearchParams()
  for (const [key, value] of Object.entries(params)) {
    if (value === undefined || value === '') continue
    if (Array.isArray(value)) {
      if (value.length === 0) continue
      search.set(key, value.join(','))
      continue
    }
    search.set(key, String(value))
  }
  const raw = search.toString()
  return raw ? `?${raw}` : ''
}

export const api = {
  health: () => request<HealthResponse>('/health'),
  me: () => request<User>('/v1/me'),
  accounts: {
    list: (query: OwnerScopeQuery & { limit?: number; offset?: number } = {}) =>
      request<Page<Account>>(`/v1/accounts${toQueryString(query)}`),
    get: (id: string) => request<Account>(`/v1/accounts/${id}`),
    create: (input: AccountInput) =>
      request<Account>('/v1/accounts', { method: 'POST', body: JSON.stringify(input) }),
    update: (id: string, input: AccountInput) =>
      request<Account>(`/v1/accounts/${id}`, { method: 'PATCH', body: JSON.stringify(input) }),
    remove: (id: string) => request<void>(`/v1/accounts/${id}`, { method: 'DELETE' }),
  },
  transactions: {
    list: (query: TxQuery = {}) =>
      request<Page<Transaction>>(`/v1/transactions${toQueryString(query)}`),
    tags: (query: OwnerScopeQuery = {}) =>
      request<{ data: string[] }>(`/v1/transactions/tags${toQueryString(query)}`),
    get: (id: string) => request<Transaction>(`/v1/transactions/${id}`),
    create: (input: TxInput) =>
      request<Transaction>('/v1/transactions', { method: 'POST', body: JSON.stringify(input) }),
    update: (id: string, input: TxInput) =>
      request<Transaction>(`/v1/transactions/${id}`, {
        method: 'PATCH',
        body: JSON.stringify(input),
      }),
    remove: (id: string) => request<void>(`/v1/transactions/${id}`, { method: 'DELETE' }),
  },
  categories: {
    list: (query: OwnerScopeQuery & { limit?: number; offset?: number } = {}) =>
      request<Page<Category>>(`/v1/categories${toQueryString(query)}`),
    create: (input: CategoryInput) =>
      request<Category>('/v1/categories', { method: 'POST', body: JSON.stringify(input) }),
    update: (id: string, input: CategoryInput) =>
      request<Category>(`/v1/categories/${id}`, {
        method: 'PATCH',
        body: JSON.stringify(input),
      }),
    remove: (id: string) => request<void>(`/v1/categories/${id}`, { method: 'DELETE' }),
  },
  transfers: {
    create: (input: TransferInput) =>
      request<Transfer>('/v1/transfers', { method: 'POST', body: JSON.stringify(input) }),
    remove: (id: string) => request<void>(`/v1/transfers/${id}`, { method: 'DELETE' }),
  },
  households: {
    list: (query: { limit?: number; offset?: number } = {}) =>
      request<Page<Household>>(`/v1/households${toQueryString(query)}`),
    get: (id: string) => request<Household>(`/v1/households/${id}`),
    create: (input: { name: string }) =>
      request<Household>('/v1/households', { method: 'POST', body: JSON.stringify(input) }),
    update: (id: string, input: { name: string }) =>
      request<Household>(`/v1/households/${id}`, { method: 'PATCH', body: JSON.stringify(input) }),
    remove: (id: string) => request<void>(`/v1/households/${id}`, { method: 'DELETE' }),
    listMembers: (householdId: string, query: { limit?: number; offset?: number } = {}) =>
      request<Page<HouseholdMember>>(
        `/v1/households/${householdId}/members${toQueryString(query)}`,
      ),
    addMember: (householdId: string, input: { email: string; role?: HouseholdRole }) =>
      request<HouseholdMember>(`/v1/households/${householdId}/members`, {
        method: 'POST',
        body: JSON.stringify(input),
      }),
    updateMemberRole: (householdId: string, userId: string, role: HouseholdRole) =>
      request<HouseholdMember>(`/v1/households/${householdId}/members/${userId}`, {
        method: 'PATCH',
        body: JSON.stringify({ role }),
      }),
    removeMember: (householdId: string, userId: string) =>
      request<void>(`/v1/households/${householdId}/members/${userId}`, { method: 'DELETE' }),
  },
  connections: {
    provider: () => request<{ provider: string }>('/v1/connections/provider'),
    createConnectToken: () =>
      request<ConnectToken>('/v1/connections/connect-token', { method: 'POST' }),
    list: (query: { limit?: number; offset?: number } = {}) =>
      request<Page<Connection>>(`/v1/connections${toQueryString(query)}`),
    create: (input: ConnectionInput) =>
      request<Connection>('/v1/connections', { method: 'POST', body: JSON.stringify(input) }),
    sync: (id: string) =>
      request<{ connection: Connection; synced: SyncResult }>(`/v1/connections/${id}/sync`, {
        method: 'POST',
      }),
    disconnect: (id: string) => request<Connection>(`/v1/connections/${id}`, { method: 'DELETE' }),
  },
  investments: {
    list: (query: OwnerScopeQuery & { limit?: number; offset?: number } = {}) =>
      request<Page<Investment>>(`/v1/investments${toQueryString(query)}`),
  },
  reconcile: {
    listUnmatched: (query: OwnerScopeQuery & { limit?: number; offset?: number } = {}) =>
      request<Page<Transaction>>(`/v1/reconcile/unmatched${toQueryString(query)}`),
    listSuggestions: (query: OwnerScopeQuery & { limit?: number; offset?: number } = {}) =>
      request<Page<ReconciliationMatch>>(`/v1/reconcile/suggestions${toQueryString(query)}`),
    listMatches: (
      query: OwnerScopeQuery & { status?: ReconcileStatus; limit?: number; offset?: number } = {},
    ) => request<Page<ReconciliationMatch>>(`/v1/reconcile/matches${toQueryString(query)}`),
    confirmMatch: (matchId: string) =>
      request<ReconciliationMatch>('/v1/reconcile/match', {
        method: 'POST',
        body: JSON.stringify({ matchId }),
      }),
    matchManual: (syncedTransactionId: string, manualTransactionId: string) =>
      request<ReconciliationMatch>('/v1/reconcile/match', {
        method: 'POST',
        body: JSON.stringify({ syncedTransactionId, manualTransactionId }),
      }),
    ignore: (syncedTransactionId: string) =>
      request<ReconciliationMatch>('/v1/reconcile/ignore', {
        method: 'POST',
        body: JSON.stringify({ syncedTransactionId }),
      }),
    unignore: (syncedTransactionId: string) =>
      request<void>('/v1/reconcile/unignore', {
        method: 'POST',
        body: JSON.stringify({ syncedTransactionId }),
      }),
  },
}
