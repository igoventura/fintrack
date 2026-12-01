// Thin API client. The browser only calls /api/*; the Vite dev proxy (and any
// reverse proxy in deploy) forwards it to the Go backend.
// Error shape follows docs/assets/api.md: { "error": { "code", "message" } }.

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

export async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const response = await fetch(`${API_BASE}${path}`, {
    ...init,
    headers: {
      Accept: 'application/json',
      ...(init.body ? { 'Content-Type': 'application/json' } : {}),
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

export const api = {
  health: () => request<HealthResponse>('/health'),
}
