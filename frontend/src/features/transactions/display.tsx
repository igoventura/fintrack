import { Badge } from '@/components/ui/badge'
import type { Installment, TxStatus, TxType } from '@/lib/api'
import { formatMoney } from '@/lib/money'
import { cn } from '@/lib/utils'

// Soft colored pills, matching the mockup's badge palette (income/posted green,
// expense/pending amber, transfer/scheduled indigo, installments violet).
const typeClass: Record<TxType, string> = {
  income:
    'border-transparent bg-emerald-50 text-emerald-700 dark:bg-emerald-500/15 dark:text-emerald-400',
  expense: 'border-transparent bg-amber-50 text-amber-700 dark:bg-amber-500/15 dark:text-amber-400',
  transfer:
    'border-transparent bg-indigo-50 text-indigo-700 dark:bg-indigo-500/15 dark:text-indigo-400',
}

const statusClass: Record<TxStatus, string> = {
  posted:
    'border-transparent bg-emerald-50 text-emerald-700 dark:bg-emerald-500/15 dark:text-emerald-400',
  pending: 'border-transparent bg-amber-50 text-amber-700 dark:bg-amber-500/15 dark:text-amber-400',
  scheduled:
    'border-transparent bg-indigo-50 text-indigo-700 dark:bg-indigo-500/15 dark:text-indigo-400',
}

export function TxStatusBadge({ status }: { status: TxStatus }) {
  return (
    <Badge variant="outline" className={statusClass[status]}>
      {status}
    </Badge>
  )
}

export function TxTypeBadge({ type }: { type: TxType }) {
  return (
    <Badge variant="outline" className={typeClass[type]}>
      {type}
    </Badge>
  )
}

export function InstallmentBadge({ installment }: { installment: Installment | null }) {
  if (!installment) return null
  return (
    <Badge
      variant="outline"
      className="ml-1 border-transparent bg-violet-50 align-middle text-violet-700 dark:bg-violet-500/15 dark:text-violet-400"
    >
      {installment.number}/{installment.total}
    </Badge>
  )
}

export function Amount({ minor, currency }: { minor: number; currency: string }) {
  return (
    <span
      className={cn(
        'tabular-nums',
        minor < 0 ? 'text-destructive' : 'text-emerald-600 dark:text-emerald-400',
      )}
    >
      {formatMoney(minor, currency)}
    </span>
  )
}
