import { useCallback, useEffect, useState } from 'react'
import { Link } from 'react-router-dom'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  api,
  type Account,
  type Category,
  type Page,
  type Transaction,
  type TxStatus,
  type TxType,
} from '@/lib/api'

import { useSpace } from '@/features/households/SpaceContext'

import { Amount, InstallmentBadge, TxStatusBadge, TxTypeBadge } from './display'

const PAGE_SIZE = 10

type Phase<T> =
  { phase: 'loading' } | { phase: 'ok'; data: T } | { phase: 'error'; message: string }

interface Filters {
  accountId: string
  type: string
  status: string
  categoryId: string
  from: string
  to: string
  search: string
}

const EMPTY_FILTERS: Filters = {
  accountId: '',
  type: '',
  status: '',
  categoryId: '',
  from: '',
  to: '',
  search: '',
}

interface DeleteTarget {
  kind: 'transaction' | 'transfer'
  id: string
}

function messageOf(error: unknown): string {
  return error instanceof Error ? error.message : 'unknown error'
}

const selectClass =
  'h-8 w-full rounded-lg border border-input bg-transparent px-2.5 text-sm outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 disabled:opacity-50'

export function TransactionsPage() {
  const { activeSpace } = useSpace()
  return <TransactionsView key={activeSpace.key} />
}

function TransactionsView() {
  const { activeSpace, scopeQuery } = useSpace()
  const [accounts, setAccounts] = useState<Account[]>([])
  const [categories, setCategories] = useState<Category[]>([])
  const [filters, setFilters] = useState<Filters>(EMPTY_FILTERS)
  const [page, setPage] = useState(0)
  const [state, setState] = useState<Phase<Page<Transaction>>>({ phase: 'loading' })
  const [upcoming, setUpcoming] = useState<Transaction[]>([])
  const [confirming, setConfirming] = useState<DeleteTarget | null>(null)
  const [pending, setPending] = useState(false)
  const [actionError, setActionError] = useState<string | null>(null)

  useEffect(() => {
    Promise.all([
      api.accounts.list({ ...scopeQuery, limit: 200 }),
      api.categories.list({ ...scopeQuery, limit: 200 }),
    ])
      .then(([accountPage, categoryPage]) => {
        setAccounts(accountPage.data)
        setCategories(categoryPage.data)
      })
      .catch((error: unknown) => setActionError(messageOf(error)))
  }, [scopeQuery])

  const load = useCallback(() => {
    api.transactions
      .list({
        ...scopeQuery,
        accountId: filters.accountId || undefined,
        type: (filters.type || undefined) as TxType | undefined,
        status: (filters.status || undefined) as TxStatus | undefined,
        categoryId: filters.categoryId || undefined,
        from: filters.from || undefined,
        to: filters.to || undefined,
        search: filters.search.trim() || undefined,
        limit: PAGE_SIZE,
        offset: page * PAGE_SIZE,
      })
      .then((data) => setState({ phase: 'ok', data }))
      .catch((error: unknown) => setState({ phase: 'error', message: messageOf(error) }))

    api.transactions
      .list({ ...scopeQuery, status: 'scheduled', limit: 100 })
      .then((data) => setUpcoming(data.data))
      .catch(() => setUpcoming([]))
  }, [filters, page, scopeQuery])

  useEffect(() => {
    load()
  }, [load])

  function updateFilter<K extends keyof Filters>(key: K, value: Filters[K]) {
    setPage(0)
    setFilters((previous) => ({ ...previous, [key]: value }))
  }

  async function handleDelete(target: DeleteTarget) {
    setPending(true)
    setActionError(null)
    try {
      if (target.kind === 'transfer') {
        await api.transfers.remove(target.id)
      } else {
        await api.transactions.remove(target.id)
      }
      setConfirming(null)
      load()
    } catch (error) {
      setActionError(messageOf(error))
    } finally {
      setPending(false)
    }
  }

  const accountName = (id: string) => accounts.find((account) => account.id === id)?.name ?? id
  const categoryName = (id: string | null) =>
    id ? (categories.find((category) => category.id === id)?.name ?? '—') : '—'

  const meta = state.phase === 'ok' ? state.data.meta : null
  const totalPages = Math.max(1, Math.ceil((meta?.total ?? 0) / PAGE_SIZE))
  const sortedUpcoming = [...upcoming].sort((a, b) => a.date.localeCompare(b.date))

  return (
    <div>
      <header className="mb-[18px]">
        <h1 className="text-[22px] font-semibold tracking-tight">Transactions</h1>
        <p className="mt-1 flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
          <Badge className="border-transparent bg-[#eef2ff] text-[#4f46e5]">
            {activeSpace.label}
          </Badge>
          <span>— filter, edit and delete.</span>
        </p>
      </header>

      <div className="mb-4 flex flex-wrap gap-2">
        <Button asChild size="lg">
          <Link to="/transactions/new">New transaction</Link>
        </Button>
        <Button asChild size="lg" variant="outline">
          <Link to="/transfers/new">New transfer</Link>
        </Button>
      </div>

      {actionError ? (
        <p className="mb-4 text-sm text-destructive" role="alert">
          {actionError}
        </p>
      ) : null}

      <section className="mb-5">
        <h2 id="upcoming-heading" className="mb-2.5 text-[15px] font-semibold tracking-tight">
          Upcoming
        </h2>
        <div
          tabIndex={0}
          role="region"
          aria-labelledby="upcoming-heading"
          className="overflow-x-auto rounded-[10px] border border-border bg-card shadow-sm"
        >
          <table className="w-full min-w-[560px] text-sm">
            <thead className="bg-muted text-left text-[11px] tracking-[0.04em] text-muted-foreground uppercase">
              <tr>
                <th className="px-3 py-2.5 font-semibold">Date</th>
                <th className="px-3 py-2.5 font-semibold">Description</th>
                <th className="px-3 py-2.5 font-semibold">Account</th>
                <th className="px-3 py-2.5 text-right font-semibold">Amount</th>
                <th className="px-3 py-2.5 font-semibold">Status</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-border">
              {sortedUpcoming.length === 0 ? (
                <tr>
                  <td colSpan={5} className="px-3 py-6 text-center text-sm text-muted-foreground">
                    Nothing scheduled.
                  </td>
                </tr>
              ) : (
                sortedUpcoming.map((transaction) => (
                  <tr key={transaction.id} className="align-middle hover:bg-muted/60">
                    <td className="px-3 py-2.5 whitespace-nowrap">{transaction.date}</td>
                    <td className="px-3 py-2.5">
                      {transaction.description || '—'}
                      <InstallmentBadge installment={transaction.installment} />
                    </td>
                    <td className="px-3 py-2.5">{accountName(transaction.accountId)}</td>
                    <td className="px-3 py-2.5 text-right">
                      <Amount minor={transaction.amount} currency={transaction.currency} />
                    </td>
                    <td className="px-3 py-2.5">
                      <TxStatusBadge status={transaction.status} />
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
        <p className="mt-2 text-xs text-muted-foreground">
          Scheduled rows are excluded from balances, spend and reconciliation until posted.
        </p>
      </section>

      <div className="mb-3.5 flex flex-wrap items-end gap-2.5 rounded-[10px] border border-border bg-card p-3 shadow-sm">
        <div className="min-w-[125px] flex-1 basis-[135px] space-y-1.5">
          <Label htmlFor="f-account">Account</Label>
          <select
            id="f-account"
            className={selectClass}
            value={filters.accountId}
            onChange={(event) => updateFilter('accountId', event.target.value)}
          >
            <option value="">All</option>
            {accounts.map((account) => (
              <option key={account.id} value={account.id}>
                {account.name}
              </option>
            ))}
          </select>
        </div>
        <div className="min-w-[115px] flex-1 basis-[120px] space-y-1.5">
          <Label htmlFor="f-type">Type</Label>
          <select
            id="f-type"
            className={selectClass}
            value={filters.type}
            onChange={(event) => updateFilter('type', event.target.value)}
          >
            <option value="">All</option>
            <option value="income">income</option>
            <option value="expense">expense</option>
            <option value="transfer">transfer</option>
          </select>
        </div>
        <div className="min-w-[115px] flex-1 basis-[120px] space-y-1.5">
          <Label htmlFor="f-status">Status</Label>
          <select
            id="f-status"
            className={selectClass}
            value={filters.status}
            onChange={(event) => updateFilter('status', event.target.value)}
          >
            <option value="">All</option>
            <option value="posted">posted</option>
            <option value="pending">pending</option>
            <option value="scheduled">scheduled</option>
          </select>
        </div>
        <div className="min-w-[125px] flex-1 basis-[135px] space-y-1.5">
          <Label htmlFor="f-category">Category</Label>
          <select
            id="f-category"
            className={selectClass}
            value={filters.categoryId}
            onChange={(event) => updateFilter('categoryId', event.target.value)}
          >
            <option value="">All</option>
            {categories.map((category) => (
              <option key={category.id} value={category.id}>
                {category.name}
              </option>
            ))}
          </select>
        </div>
        <div className="min-w-[130px] flex-1 basis-[140px] space-y-1.5">
          <Label htmlFor="f-from">From</Label>
          <Input
            id="f-from"
            type="date"
            value={filters.from}
            onChange={(event) => updateFilter('from', event.target.value)}
          />
        </div>
        <div className="min-w-[130px] flex-1 basis-[140px] space-y-1.5">
          <Label htmlFor="f-to">To</Label>
          <Input
            id="f-to"
            type="date"
            value={filters.to}
            onChange={(event) => updateFilter('to', event.target.value)}
          />
        </div>
        <div className="min-w-[180px] flex-1 basis-[200px] space-y-1.5">
          <Label htmlFor="f-search">Search</Label>
          <Input
            id="f-search"
            type="text"
            placeholder="description…"
            value={filters.search}
            onChange={(event) => updateFilter('search', event.target.value)}
          />
        </div>
      </div>

      {state.phase === 'loading' ? (
        <p className="text-sm text-muted-foreground">Loading transactions…</p>
      ) : state.phase === 'error' ? (
        <Card>
          <CardContent className="space-y-3 pt-0">
            <p className="text-sm text-destructive">{state.message}</p>
            <Button variant="outline" onClick={load}>
              Try again
            </Button>
          </CardContent>
        </Card>
      ) : (
        <div
          tabIndex={0}
          role="region"
          aria-label="Transactions"
          className="overflow-x-auto rounded-[10px] border border-border bg-card shadow-sm"
        >
          <table className="w-full min-w-[640px] text-sm">
            <thead className="bg-muted text-left text-[11px] tracking-[0.04em] text-muted-foreground uppercase">
              <tr>
                <th className="px-3 py-2.5 font-semibold">Date</th>
                <th className="px-3 py-2.5 font-semibold">Description</th>
                <th className="px-3 py-2.5 font-semibold">Account</th>
                <th className="px-3 py-2.5 font-semibold">Category</th>
                <th className="px-3 py-2.5 font-semibold">Type</th>
                <th className="px-3 py-2.5 text-right font-semibold">Amount</th>
                <th className="px-3 py-2.5 font-semibold">Status</th>
                <th className="px-3 py-2.5 text-right font-semibold">
                  <span className="sr-only">Actions</span>
                </th>
              </tr>
            </thead>
            <tbody className="divide-y divide-border">
              {state.data.data.length === 0 ? (
                <tr>
                  <td colSpan={8} className="px-3 py-6 text-center text-sm text-muted-foreground">
                    No transactions found.
                  </td>
                </tr>
              ) : (
                state.data.data.map((transaction) => {
                  const target: DeleteTarget = transaction.transferId
                    ? { kind: 'transfer', id: transaction.transferId }
                    : { kind: 'transaction', id: transaction.id }
                  const isConfirming =
                    confirming?.kind === target.kind && confirming.id === target.id
                  return (
                    <tr key={transaction.id} className="align-middle hover:bg-muted/60">
                      <td className="px-3 py-2.5 whitespace-nowrap">{transaction.date}</td>
                      <td className="px-3 py-2.5">
                        {transaction.description || '—'}
                        <InstallmentBadge installment={transaction.installment} />
                      </td>
                      <td className="px-3 py-2.5">{accountName(transaction.accountId)}</td>
                      <td className="px-3 py-2.5">{categoryName(transaction.categoryId)}</td>
                      <td className="px-3 py-2.5">
                        <TxTypeBadge type={transaction.type} />
                      </td>
                      <td className="px-3 py-2.5 text-right">
                        <Amount minor={transaction.amount} currency={transaction.currency} />
                      </td>
                      <td className="px-3 py-2.5">
                        <TxStatusBadge status={transaction.status} />
                      </td>
                      <td className="px-3 py-2.5">
                        <div className="flex items-center justify-end gap-1">
                          {isConfirming ? (
                            <>
                              <Button
                                size="sm"
                                variant="ghost"
                                onClick={() => setConfirming(null)}
                                disabled={pending}
                              >
                                Cancel
                              </Button>
                              <Button
                                size="sm"
                                variant="destructive"
                                onClick={() => void handleDelete(target)}
                                disabled={pending}
                              >
                                {pending ? 'Deleting…' : 'Confirm'}
                              </Button>
                            </>
                          ) : transaction.transferId ? (
                            <Button
                              size="sm"
                              variant="ghost"
                              className="text-destructive hover:bg-destructive/10 hover:text-destructive"
                              onClick={() => {
                                setActionError(null)
                                setConfirming(target)
                              }}
                            >
                              Delete transfer
                            </Button>
                          ) : (
                            <>
                              <Button asChild size="sm" variant="ghost">
                                <Link to={`/transactions/${transaction.id}/edit`}>Edit</Link>
                              </Button>
                              <Button
                                size="sm"
                                variant="ghost"
                                className="text-destructive hover:bg-destructive/10 hover:text-destructive"
                                onClick={() => {
                                  setActionError(null)
                                  setConfirming(target)
                                }}
                              >
                                Delete
                              </Button>
                            </>
                          )}
                        </div>
                      </td>
                    </tr>
                  )
                })
              )}
            </tbody>
          </table>
          <div className="flex flex-wrap items-center justify-between gap-2 border-t border-border px-3 py-2 text-xs text-muted-foreground">
            <span>
              Page {page + 1} of {totalPages} · {meta?.total ?? 0} total
            </span>
            <div className="flex gap-1">
              <Button
                size="sm"
                variant="outline"
                onClick={() => setPage((current) => Math.max(0, current - 1))}
                disabled={page <= 0}
              >
                Prev
              </Button>
              <Button
                size="sm"
                variant="outline"
                onClick={() => setPage((current) => current + 1)}
                disabled={page >= totalPages - 1}
              >
                Next
              </Button>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
