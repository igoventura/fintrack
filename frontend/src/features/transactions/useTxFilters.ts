import { useCallback, useMemo } from 'react'
import { useSearchParams } from 'react-router-dom'

import type { TxQuery, TxStatus, TxType } from '@/lib/api'
import { isValidPeriodKey, type Period, type PeriodKey } from '@/lib/period'

export interface TxFilters {
  accountIds: string[]
  type: TxType | ''
  status: TxStatus | ''
  categoryIds: string[]
  tags: string[]
  search: string
}

const VALID_TYPES = new Set<string>(['income', 'expense', 'transfer'])
const VALID_STATUSES = new Set<string>(['posted', 'pending', 'scheduled'])

function parseList(raw: string | null): string[] {
  if (!raw) return []
  const seen = new Set<string>()
  const result: string[] = []
  for (const part of raw.split(',')) {
    const trimmed = part.trim()
    if (trimmed && !seen.has(trimmed)) {
      seen.add(trimmed)
      result.push(trimmed)
    }
  }
  return result
}

export interface UseTxFiltersOptions {
  periodParam: 'month' | 'statement'
  defaultPeriodKey: PeriodKey
}

export function useTxFilters({ periodParam, defaultPeriodKey }: UseTxFiltersOptions) {
  const [searchParams, setSearchParams] = useSearchParams()

  const rawPeriod = searchParams.get(periodParam)
  const periodKey: PeriodKey = isValidPeriodKey(rawPeriod) ? rawPeriod : defaultPeriodKey

  const accountsParam = searchParams.get('accounts')
  const categoriesParam = searchParams.get('categories')
  const tagsParam = searchParams.get('tags')
  const rawType = searchParams.get('type') ?? ''
  const rawStatus = searchParams.get('status') ?? ''
  const search = searchParams.get('q') ?? ''
  const rawPage = Number(searchParams.get('page') ?? '1')
  const page = Number.isInteger(rawPage) && rawPage > 1 ? rawPage - 1 : 0

  const filters: TxFilters = useMemo(
    () => ({
      accountIds: parseList(accountsParam),
      type: VALID_TYPES.has(rawType) ? (rawType as TxType) : '',
      status: VALID_STATUSES.has(rawStatus) ? (rawStatus as TxStatus) : '',
      categoryIds: parseList(categoriesParam),
      tags: parseList(tagsParam),
      search,
    }),
    [accountsParam, categoriesParam, rawStatus, rawType, search, tagsParam],
  )

  const setPeriodKey = useCallback(
    (nextKey: PeriodKey) => {
      setSearchParams(
        (prev) => {
          const next = new URLSearchParams(prev)
          next.set(periodParam, nextKey)
          next.delete('page')
          return next
        },
        { replace: true },
      )
    },
    [periodParam, setSearchParams],
  )

  const setFilters = useCallback(
    (patch: Partial<TxFilters>) => {
      setSearchParams(
        (prev) => {
          const next = new URLSearchParams(prev)
          if (patch.accountIds !== undefined) {
            if (patch.accountIds.length > 0) next.set('accounts', patch.accountIds.join(','))
            else next.delete('accounts')
          }
          if (patch.type !== undefined) {
            if (patch.type) next.set('type', patch.type)
            else next.delete('type')
          }
          if (patch.status !== undefined) {
            if (patch.status) next.set('status', patch.status)
            else next.delete('status')
          }
          if (patch.categoryIds !== undefined) {
            if (patch.categoryIds.length > 0) next.set('categories', patch.categoryIds.join(','))
            else next.delete('categories')
          }
          if (patch.tags !== undefined) {
            if (patch.tags.length > 0) next.set('tags', patch.tags.join(','))
            else next.delete('tags')
          }
          if (patch.search !== undefined) {
            const trimmed = patch.search.trim()
            if (trimmed) next.set('q', trimmed)
            else next.delete('q')
          }
          next.delete('page')
          return next
        },
        { replace: true },
      )
    },
    [setSearchParams],
  )

  const setPage = useCallback(
    (nextPage: number) => {
      setSearchParams(
        (prev) => {
          const next = new URLSearchParams(prev)
          if (nextPage > 0) next.set('page', String(nextPage + 1))
          else next.delete('page')
          return next
        },
        { replace: true },
      )
    },
    [setSearchParams],
  )

  const clearEntityFilters = useCallback(() => {
    setSearchParams(
      (prev) => {
        if (
          !prev.has('accounts') &&
          !prev.has('categories') &&
          !prev.has('tags') &&
          !prev.has('page')
        ) {
          return prev
        }
        const next = new URLSearchParams(prev)
        next.delete('accounts')
        next.delete('categories')
        next.delete('tags')
        next.delete('page')
        return next
      },
      { replace: true },
    )
  }, [setSearchParams])

  const clearAllFilters = useCallback(() => {
    setSearchParams(
      (prev) => {
        const next = new URLSearchParams(prev)
        next.delete('accounts')
        next.delete('type')
        next.delete('status')
        next.delete('categories')
        next.delete('tags')
        next.delete('q')
        next.delete('page')
        return next
      },
      { replace: true },
    )
  }, [setSearchParams])

  const hasActiveFilters =
    filters.accountIds.length > 0 ||
    filters.type !== '' ||
    filters.status !== '' ||
    filters.categoryIds.length > 0 ||
    filters.tags.length > 0 ||
    filters.search.trim() !== ''

  const toQuery = useCallback(
    (period: Period, extra: Partial<TxQuery> = {}): TxQuery => ({
      ...extra,
      from: period.from,
      to: period.to,
      includeScheduled: true,
      accountIds: filters.accountIds.length > 0 ? filters.accountIds : undefined,
      type: filters.type || undefined,
      status: filters.status || undefined,
      categoryIds: filters.categoryIds.length > 0 ? filters.categoryIds : undefined,
      tags: filters.tags.length > 0 ? filters.tags : undefined,
      search: filters.search.trim() || undefined,
    }),
    [filters],
  )

  return {
    periodKey,
    setPeriodKey,
    filters,
    setFilters,
    page,
    setPage,
    clearEntityFilters,
    clearAllFilters,
    hasActiveFilters,
    toQuery,
  }
}
