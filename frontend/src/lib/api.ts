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
  balance: number
  ownerType: 'user' | 'household'
  ownerUserId: string | null
  ownerHouseholdId: string | null
  source: 'manual' | 'synced'
  externalAccountId: string | null
  connectionId: string | null
  status: AccountStatus
}

export interface AccountInput {
  name: string
  type: AccountType
  currency: string
  institution?: string | null
  accountNumber?: string | null
  creditLimit?: number | null
  balance?: number
  ownerType?: 'user' | 'household'
}

export interface Page<T> {
  data: T[]
  meta: { limit: number; offset: number; total: number }
}

export const api = {
  health: () => request<HealthResponse>('/health'),
  me: () => request<User>('/v1/me'),
  accounts: {
    list: () => request<Page<Account>>('/v1/accounts'),
    get: (id: string) => request<Account>(`/v1/accounts/${id}`),
    create: (input: AccountInput) =>
      request<Account>('/v1/accounts', { method: 'POST', body: JSON.stringify(input) }),
    update: (id: string, input: AccountInput) =>
      request<Account>(`/v1/accounts/${id}`, { method: 'PATCH', body: JSON.stringify(input) }),
    remove: (id: string) => request<void>(`/v1/accounts/${id}`, { method: 'DELETE' }),
  },
}
