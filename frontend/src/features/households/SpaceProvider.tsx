import { useCallback, useEffect, useMemo, useState, type ReactNode } from 'react'

import { api, type Household, type OwnerScopeQuery, type OwnerType, type User } from '@/lib/api'

import { SpaceContext, type ActiveSpace, type SpaceContextValue } from './SpaceContext'

const STORAGE_KEY = 'fintrack-context'

interface StoredContext {
  ownerType: OwnerType
  ownerId: string
}

function readStoredContext(): StoredContext | null {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (!raw) return null
    const parsed = JSON.parse(raw) as Partial<StoredContext>
    if (
      (parsed.ownerType === 'user' || parsed.ownerType === 'household') &&
      typeof parsed.ownerId === 'string' &&
      parsed.ownerId
    ) {
      return { ownerType: parsed.ownerType, ownerId: parsed.ownerId }
    }
    return null
  } catch {
    return null
  }
}

function writeStoredContext(next: StoredContext | null) {
  try {
    if (next) localStorage.setItem(STORAGE_KEY, JSON.stringify(next))
    else localStorage.removeItem(STORAGE_KEY)
  } catch {
    // ignore storage errors in restricted environments
  }
}

function messageOf(error: unknown): string {
  return error instanceof Error ? error.message : 'unknown error'
}

export function SpaceProvider({ children }: { children: ReactNode }) {
  const [me, setMe] = useState<User | null>(null)
  const [households, setHouseholds] = useState<Household[]>([])
  const [selected, setSelected] = useState<StoredContext | null>(() => readStoredContext())
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  const refreshHouseholds = useCallback(() => {
    return Promise.all([api.me(), api.households.list({ limit: 200 })])
      .then(([user, page]) => {
        setMe(user)
        setHouseholds(page.data)
        setError(null)
        setLoading(false)
      })
      .catch((err: unknown) => {
        setError(messageOf(err))
        setLoading(false)
      })
  }, [])

  useEffect(() => {
    let active = true
    Promise.all([api.me(), api.households.list({ limit: 200 })])
      .then(([user, page]) => {
        if (!active) return
        setMe(user)
        setHouseholds(page.data)
        setError(null)
        setLoading(false)
      })
      .catch((err: unknown) => {
        if (!active) return
        setError(messageOf(err))
        setLoading(false)
      })
    return () => {
      active = false
    }
  }, [])

  const selectSpace = useCallback((ownerType: OwnerType, ownerId: string) => {
    const next: StoredContext = { ownerType, ownerId }
    setSelected(next)
    writeStoredContext(next)
  }, [])

  const activeSpace = useMemo<ActiveSpace>(() => {
    if (selected?.ownerType === 'household') {
      const match = households.find((household) => household.id === selected.ownerId)
      if (match) {
        return {
          key: `household:${match.id}`,
          ownerType: 'household',
          ownerId: match.id,
          label: match.name,
          role: match.role ?? null,
        }
      }
    }
    const userId = me?.id ?? ''
    return {
      key: `user:${userId}`,
      ownerType: 'user',
      ownerId: userId,
      label: 'Personal',
      role: 'owner',
    }
  }, [households, me, selected])

  const manageableHouseholds = useMemo(
    () => households.filter((h) => h.role === 'owner' || h.role === 'admin'),
    [households],
  )

  const canManageSpace = useMemo(() => {
    if (activeSpace.ownerType === 'user') return true
    return activeSpace.role === 'owner' || activeSpace.role === 'admin'
  }, [activeSpace])

  const scopeQuery = useMemo<OwnerScopeQuery>(() => {
    if (activeSpace.ownerType === 'household' && activeSpace.ownerId) {
      return { ownerType: 'household', ownerId: activeSpace.ownerId }
    }
    return { ownerType: 'user' }
  }, [activeSpace])

  const ownerLabel = useCallback(
    (ownerType: OwnerType, ownerHouseholdId: string | null) => {
      if (ownerType === 'household') {
        const match = households.find((h) => h.id === ownerHouseholdId)
        return match ? `Shared · ${match.name}` : 'Shared'
      }
      return 'Personal'
    },
    [households],
  )

  const value = useMemo<SpaceContextValue>(
    () => ({
      me,
      households,
      manageableHouseholds,
      activeSpace,
      canManageSpace,
      scopeQuery,
      loading,
      error,
      selectSpace,
      refreshHouseholds,
      ownerLabel,
    }),
    [
      me,
      households,
      manageableHouseholds,
      activeSpace,
      canManageSpace,
      scopeQuery,
      loading,
      error,
      selectSpace,
      refreshHouseholds,
      ownerLabel,
    ],
  )

  return <SpaceContext.Provider value={value}>{children}</SpaceContext.Provider>
}
