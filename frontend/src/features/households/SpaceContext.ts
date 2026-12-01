import { createContext, useContext } from 'react'

import type { Household, HouseholdRole, OwnerScopeQuery, OwnerType, User } from '@/lib/api'

export interface ActiveSpace {
  key: string
  ownerType: OwnerType
  ownerId: string
  label: string
  role: HouseholdRole | null
}

export interface SpaceContextValue {
  me: User | null
  households: Household[]
  manageableHouseholds: Household[]
  activeSpace: ActiveSpace
  canManageSpace: boolean
  scopeQuery: OwnerScopeQuery
  loading: boolean
  error: string | null
  selectSpace: (ownerType: OwnerType, ownerId: string) => void
  refreshHouseholds: () => Promise<void>
  ownerLabel: (ownerType: OwnerType, ownerHouseholdId: string | null) => string
}

export const SpaceContext = createContext<SpaceContextValue | null>(null)

export function useSpace(): SpaceContextValue {
  const ctx = useContext(SpaceContext)
  if (!ctx) throw new Error('useSpace must be used inside SpaceProvider')
  return ctx
}
