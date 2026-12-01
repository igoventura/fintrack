import { useEffect, useRef, useState, type ReactNode } from 'react'
import { Check, ChevronDown, ChevronLeft, ChevronRight, Search, X } from 'lucide-react'
import { cn } from 'cn'

import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import type { Account, Category, TxStatus, TxType } from '@/lib/api'
import { shiftKey, type Period, type PeriodKey } from '@/lib/period'

import type { TxFilters } from './useTxFilters'

interface FilterOption {
  value: string
  label: string
}

const TYPE_OPTIONS: FilterOption[] = [
  { value: 'income', label: 'Income' },
  { value: 'expense', label: 'Expense' },
  { value: 'transfer', label: 'Transfer' },
]

const STATUS_OPTIONS: FilterOption[] = [
  { value: 'posted', label: 'Posted' },
  { value: 'pending', label: 'Pending' },
  { value: 'scheduled', label: 'Scheduled' },
]

interface PeriodNavigatorProps {
  period: Period
  currentKey: PeriodKey
  onSelect: (key: PeriodKey) => void
  unitLabel?: string
}

export function PeriodNavigator({
  period,
  currentKey,
  onSelect,
  unitLabel = 'month',
}: PeriodNavigatorProps) {
  const isCurrent = period.key === currentKey

  return (
    <div className="flex flex-col items-center">
      <div className="flex items-center gap-1">
        <Button
          type="button"
          variant="ghost"
          size="icon-sm"
          aria-label={`Previous ${unitLabel}`}
          onClick={() => onSelect(shiftKey(period.key, -1))}
        >
          <ChevronLeft className="size-4" />
        </Button>
        <button
          type="button"
          onClick={() => onSelect(currentKey)}
          title={isCurrent ? `Current ${unitLabel}` : `Jump to current ${unitLabel}`}
          aria-live="polite"
          className={cn(
            'min-w-[152px] rounded-md px-2.5 py-1 text-center text-sm font-semibold tracking-tight transition-colors hover:bg-muted focus-visible:outline-none focus-visible:ring-3 focus-visible:ring-ring/50',
            !isCurrent && 'text-primary',
          )}
        >
          {period.label}
        </button>
        <Button
          type="button"
          variant="ghost"
          size="icon-sm"
          aria-label={`Next ${unitLabel}`}
          onClick={() => onSelect(shiftKey(period.key, 1))}
        >
          <ChevronRight className="size-4" />
        </Button>
      </div>
      {period.subLabel ? (
        <p className="mt-0.5 text-xs text-muted-foreground">{period.subLabel}</p>
      ) : null}
    </div>
  )
}

interface SingleFilterChipProps {
  label: string
  value: string
  options: FilterOption[]
  onChange: (value: string) => void
}

function SingleFilterChip({ label, value, options, onChange }: SingleFilterChipProps) {
  const [open, setOpen] = useState(false)
  const selected = options.find((opt) => opt.value === value)
  const active = Boolean(selected)

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        <button
          type="button"
          className={cn(
            'inline-flex h-8 items-center gap-1 rounded-full border px-3 text-xs font-medium transition-colors outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50',
            active
              ? 'border-primary/25 bg-primary/10 text-primary hover:bg-primary/15'
              : 'border-transparent bg-transparent text-muted-foreground hover:bg-muted hover:text-foreground',
          )}
        >
          <span>{selected ? `${label}: ${selected.label}` : label}</span>
          <ChevronDown className="size-3.5 opacity-70" />
        </button>
      </PopoverTrigger>
      <PopoverContent className="w-44 p-1" role="menu" aria-label={label}>
        <button
          type="button"
          role="menuitemradio"
          aria-checked={!value}
          onClick={() => {
            onChange('')
            setOpen(false)
          }}
          className="flex w-full items-center justify-between rounded-md px-2.5 py-1.5 text-left text-sm hover:bg-muted"
        >
          <span>All</span>
          {!value ? <Check className="size-3.5 text-primary" /> : null}
        </button>
        {options.map((option) => {
          const checked = option.value === value
          return (
            <button
              key={option.value}
              type="button"
              role="menuitemradio"
              aria-checked={checked}
              onClick={() => {
                onChange(checked ? '' : option.value)
                setOpen(false)
              }}
              className="flex w-full items-center justify-between rounded-md px-2.5 py-1.5 text-left text-sm hover:bg-muted"
            >
              <span>{option.label}</span>
              {checked ? <Check className="size-3.5 text-primary" /> : null}
            </button>
          )
        })}
      </PopoverContent>
    </Popover>
  )
}

interface MultiFilterChipProps {
  label: string
  values: string[]
  options: FilterOption[]
  emptyText: string
  onChange: (values: string[]) => void
}

function MultiFilterChip({ label, values, options, emptyText, onChange }: MultiFilterChipProps) {
  const selectedSet = new Set(values)
  const active = values.length > 0

  function toggle(val: string) {
    if (selectedSet.has(val)) {
      onChange(values.filter((item) => item !== val))
    } else {
      onChange([...values, val])
    }
  }

  return (
    <Popover>
      <PopoverTrigger asChild>
        <button
          type="button"
          className={cn(
            'inline-flex h-8 items-center gap-1 rounded-full border px-3 text-xs font-medium transition-colors outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50',
            active
              ? 'border-primary/25 bg-primary/10 text-primary hover:bg-primary/15'
              : 'border-transparent bg-transparent text-muted-foreground hover:bg-muted hover:text-foreground',
          )}
        >
          <span>{active ? `${label} · ${values.length}` : label}</span>
          <ChevronDown className="size-3.5 opacity-70" />
        </button>
      </PopoverTrigger>
      <PopoverContent className="w-56 p-1" role="menu" aria-label={label}>
        {options.length === 0 ? (
          <p className="px-2.5 py-2 text-xs text-muted-foreground">{emptyText}</p>
        ) : (
          <div className="max-h-56 overflow-y-auto">
            {options.map((option) => {
              const checked = selectedSet.has(option.value)
              return (
                <button
                  key={option.value}
                  type="button"
                  role="menuitemcheckbox"
                  aria-checked={checked}
                  onClick={() => toggle(option.value)}
                  className="flex w-full items-center justify-between gap-2 rounded-md px-2.5 py-1.5 text-left text-sm hover:bg-muted"
                >
                  <span className="truncate">{option.label}</span>
                  <span
                    className={cn(
                      'flex size-4 shrink-0 items-center justify-center rounded border',
                      checked
                        ? 'border-primary bg-primary text-primary-foreground'
                        : 'border-input bg-background',
                    )}
                  >
                    {checked ? <Check className="size-3" /> : null}
                  </span>
                </button>
              )
            })}
          </div>
        )}
        {active ? (
          <div className="mt-1 border-t border-border pt-1">
            <button
              type="button"
              onClick={() => onChange([])}
              className="w-full rounded-md px-2.5 py-1 text-left text-xs font-medium text-muted-foreground hover:bg-muted hover:text-foreground"
            >
              Clear {label.toLowerCase()}
            </button>
          </div>
        ) : null}
      </PopoverContent>
    </Popover>
  )
}

export interface TransactionFilterBarProps {
  period: Period
  currentPeriodKey: PeriodKey
  unitLabel?: string
  onPeriodChange: (key: PeriodKey) => void
  leftSlot?: ReactNode
  rightSlot?: ReactNode
  hint?: ReactNode
  showOrigin?: boolean
  accounts?: Account[]
  categories: Category[]
  tags: string[]
  value: TxFilters
  hasActiveFilters: boolean
  onChange: (patch: Partial<TxFilters>) => void
  onClearAll: () => void
}

export function TransactionFilterBar({
  period,
  currentPeriodKey,
  unitLabel = 'month',
  onPeriodChange,
  leftSlot,
  rightSlot,
  hint,
  showOrigin = false,
  accounts = [],
  categories,
  tags,
  value,
  hasActiveFilters,
  onChange,
  onClearAll,
}: TransactionFilterBarProps) {
  const [searchOpen, setSearchOpen] = useState(Boolean(value.search))
  const [draftSearch, setDraftSearch] = useState(value.search)
  const [prevUrlSearch, setPrevUrlSearch] = useState(value.search)
  const searchInputRef = useRef<HTMLInputElement>(null)

  // Keep draft synchronized when URL search is changed externally (e.g. Clear / browser back).
  if (value.search !== prevUrlSearch) {
    setPrevUrlSearch(value.search)
    setDraftSearch(value.search)
    if (value.search && !searchOpen) {
      setSearchOpen(true)
    }
  }

  useEffect(() => {
    const trimmed = draftSearch.trim()
    if (trimmed === value.search.trim()) return
    const timer = window.setTimeout(() => {
      setPrevUrlSearch(trimmed)
      onChange({ search: trimmed })
    }, 300)
    return () => window.clearTimeout(timer)
  }, [draftSearch, onChange, value.search])

  function openSearch() {
    setSearchOpen(true)
    window.setTimeout(() => searchInputRef.current?.focus(), 0)
  }

  function clearSearch() {
    setDraftSearch('')
    setPrevUrlSearch('')
    if (value.search) {
      onChange({ search: '' })
    }
    setSearchOpen(false)
  }

  const accountOptions: FilterOption[] = accounts.map((a) => ({ value: a.id, label: a.name }))
  const categoryOptions: FilterOption[] = categories.map((c) => ({ value: c.id, label: c.name }))
  const tagOptions: FilterOption[] = tags.map((t) => ({ value: t, label: t }))

  return (
    <div className="mb-4 space-y-3">
      <div className="grid grid-cols-1 items-center gap-3 sm:grid-cols-[1fr_auto_1fr]">
        <div className="flex flex-wrap items-center gap-2 sm:justify-self-start">{leftSlot}</div>
        <div className="justify-self-center">
          <PeriodNavigator
            period={period}
            currentKey={currentPeriodKey}
            onSelect={onPeriodChange}
            unitLabel={unitLabel}
          />
        </div>
        <div className="flex flex-wrap items-center gap-2 sm:justify-self-end">{rightSlot}</div>
      </div>

      {hint ? <div className="text-center text-xs text-muted-foreground">{hint}</div> : null}

      <div className="flex flex-wrap items-center gap-1.5">
        <div className="flex min-h-10 flex-1 flex-wrap items-center gap-1 rounded-full border border-border bg-card px-2 py-1 shadow-sm">
          {showOrigin ? (
            <MultiFilterChip
              label="Origin"
              values={value.accountIds}
              options={accountOptions}
              emptyText="No accounts yet."
              onChange={(accountIds) => onChange({ accountIds })}
            />
          ) : null}
          <SingleFilterChip
            label="Type"
            value={value.type}
            options={TYPE_OPTIONS}
            onChange={(type) => onChange({ type: type as TxType | '' })}
          />
          <SingleFilterChip
            label="Status"
            value={value.status}
            options={STATUS_OPTIONS}
            onChange={(status) => onChange({ status: status as TxStatus | '' })}
          />
          <MultiFilterChip
            label="Categories"
            values={value.categoryIds}
            options={categoryOptions}
            emptyText="No categories yet."
            onChange={(categoryIds) => onChange({ categoryIds })}
          />
          <MultiFilterChip
            label="Tags"
            values={value.tags}
            options={tagOptions}
            emptyText="No tags yet."
            onChange={(tagsList) => onChange({ tags: tagsList })}
          />

          {searchOpen ? (
            <div className="ml-auto flex min-w-[160px] flex-1 items-center gap-1 pl-1 sm:max-w-[240px]">
              <Input
                ref={searchInputRef}
                type="text"
                value={draftSearch}
                placeholder="Search description…"
                aria-label="Search transactions"
                onChange={(event) => setDraftSearch(event.target.value)}
                onKeyDown={(event) => {
                  if (event.key === 'Escape' && !draftSearch) {
                    setSearchOpen(false)
                  }
                }}
                className="h-7 rounded-full border-0 bg-muted/60 px-3 text-xs shadow-none focus-visible:ring-2"
              />
              <Button
                type="button"
                variant="ghost"
                size="icon-xs"
                aria-label="Clear search"
                onClick={clearSearch}
              >
                <X className="size-3.5" />
              </Button>
            </div>
          ) : null}

          {hasActiveFilters ? (
            <button
              type="button"
              onClick={() => {
                setDraftSearch('')
                setPrevUrlSearch('')
                setSearchOpen(false)
                onClearAll()
              }}
              className="ml-auto rounded-full px-2.5 py-1 text-xs font-medium text-muted-foreground hover:bg-muted hover:text-foreground"
            >
              Clear
            </button>
          ) : null}
        </div>

        <Button
          type="button"
          variant={searchOpen || value.search ? 'secondary' : 'outline'}
          size="icon-lg"
          aria-label="Toggle search"
          aria-expanded={searchOpen}
          onClick={() => (searchOpen ? clearSearch() : openSearch())}
          className="rounded-full bg-card shadow-sm"
        >
          <Search className="size-4" />
        </Button>
      </div>
    </div>
  )
}
