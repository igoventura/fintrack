import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { api, type Account, type Category, type Transaction, type User } from '@/lib/api'

import { useSpace } from '@/features/households/SpaceContext'
import { Amount, InstallmentBadge, TxStatusBadge } from '@/features/transactions/display'

type Phase<T> =
  { phase: 'loading' } | { phase: 'ok'; data: T } | { phase: 'error'; message: string }

interface DashboardData {
  me: User
  accounts: Account[]
  transactions: Transaction[]
  categories: Category[]
}

function messageOf(error: unknown): string {
  return error instanceof Error ? error.message : 'unknown error'
}

export function HomePage() {
  const { activeSpace, canManageSpace, scopeQuery } = useSpace()
  const [state, setState] = useState<Phase<DashboardData>>({ phase: 'loading' })

  useEffect(() => {
    let active = true
    Promise.all([
      api.me(),
      api.accounts.list({ ...scopeQuery, limit: 200 }),
      api.transactions.list({ ...scopeQuery, limit: 100, includeScheduled: true }),
      api.categories.list({ ...scopeQuery, limit: 200 }),
    ])
      .then(([me, accountPage, transactionPage, categoryPage]) => {
        if (!active) return
        setState({
          phase: 'ok',
          data: {
            me,
            accounts: accountPage.data,
            transactions: transactionPage.data,
            categories: categoryPage.data,
          },
        })
      })
      .catch((error: unknown) => {
        if (!active) return
        setState({ phase: 'error', message: messageOf(error) })
      })
    return () => {
      active = false
    }
  }, [scopeQuery])

  if (state.phase === 'loading') {
    return <p className="text-sm text-muted-foreground">Loading dashboard…</p>
  }

  if (state.phase === 'error') {
    return <p className="text-sm text-destructive">{state.message}</p>
  }

  const { me, accounts, transactions, categories } = state.data

  const totals = new Map<string, number>()
  for (const account of accounts) {
    totals.set(account.currency, (totals.get(account.currency) ?? 0) + account.balance)
  }

  const recent = transactions
    .filter((transaction) => transaction.status !== 'scheduled')
    .slice(0, 6)
  const upcoming = transactions
    .filter((transaction) => transaction.status === 'scheduled')
    .sort((a, b) => a.date.localeCompare(b.date))

  const accountName = (id: string) => accounts.find((account) => account.id === id)?.name ?? id
  const categoryName = (id: string | null) =>
    id ? (categories.find((category) => category.id === id)?.name ?? '—') : '—'

  return (
    <div>
      <header className="mb-[18px]">
        <h1 className="text-[22px] font-semibold tracking-tight">Dashboard</h1>
        <p className="mt-1 flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
          <span>Welcome back, {me.displayName || me.email}.</span>
          <Badge className="border-transparent bg-[#eef2ff] text-[#4f46e5]">
            {activeSpace.label}
          </Badge>
        </p>
      </header>

      <div className="mb-5 grid gap-3.5 sm:grid-cols-2 lg:grid-cols-3">
        {totals.size === 0 ? (
          <Card size="sm">
            <CardHeader>
              <CardDescription>Total balance</CardDescription>
              <CardTitle className="text-xl">No accounts yet</CardTitle>
            </CardHeader>
          </Card>
        ) : (
          [...totals.entries()].map(([currency, total]) => (
            <Card key={currency} size="sm">
              <CardHeader>
                <CardDescription>Total balance · {currency}</CardDescription>
                <CardTitle className="text-xl">
                  <Amount minor={total} currency={currency} />
                </CardTitle>
                <p className="text-xs text-muted-foreground">
                  {accounts.filter((account) => account.currency === currency).length} account(s)
                </p>
              </CardHeader>
            </Card>
          ))
        )}
      </div>

      <div className="mb-4 flex flex-wrap gap-2">
        <Button asChild size="lg">
          <Link to="/transactions/new">New transaction</Link>
        </Button>
        <Button asChild size="lg" variant="outline">
          <Link to="/transfers/new">New transfer</Link>
        </Button>
        {canManageSpace ? (
          <Button asChild size="lg" variant="outline">
            <Link to="/accounts/new">Add account</Link>
          </Button>
        ) : (
          <Button
            size="lg"
            variant="outline"
            disabled
            title="Only household owners and admins can add shared accounts"
          >
            Add account
          </Button>
        )}
        <Button asChild size="lg" variant="outline">
          <Link to="/connect">Connect bank</Link>
        </Button>
      </div>

      <section className="mb-5">
        <h2 id="upcoming-heading" className="mb-2.5 text-[15px] font-semibold tracking-tight">
          Upcoming ({upcoming.length})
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
              {upcoming.length === 0 ? (
                <tr>
                  <td colSpan={5} className="px-3 py-6 text-center text-sm text-muted-foreground">
                    Nothing scheduled.
                  </td>
                </tr>
              ) : (
                upcoming.map((transaction) => (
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
      </section>

      <section>
        <h2 id="recent-heading" className="mb-2.5 text-[15px] font-semibold tracking-tight">
          Recent transactions
        </h2>
        <div
          tabIndex={0}
          role="region"
          aria-labelledby="recent-heading"
          className="overflow-x-auto rounded-[10px] border border-border bg-card shadow-sm"
        >
          <table className="w-full min-w-[600px] text-sm">
            <thead className="bg-muted text-left text-[11px] tracking-[0.04em] text-muted-foreground uppercase">
              <tr>
                <th className="px-3 py-2.5 font-semibold">Date</th>
                <th className="px-3 py-2.5 font-semibold">Description</th>
                <th className="px-3 py-2.5 font-semibold">Account</th>
                <th className="px-3 py-2.5 font-semibold">Category</th>
                <th className="px-3 py-2.5 text-right font-semibold">Amount</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-border">
              {recent.length === 0 ? (
                <tr>
                  <td colSpan={5} className="px-3 py-6 text-center text-sm text-muted-foreground">
                    No transactions yet.
                  </td>
                </tr>
              ) : (
                recent.map((transaction) => (
                  <tr key={transaction.id} className="align-middle hover:bg-muted/60">
                    <td className="px-3 py-2.5 whitespace-nowrap">{transaction.date}</td>
                    <td className="px-3 py-2.5">
                      {transaction.description || '—'}
                      <InstallmentBadge installment={transaction.installment} />
                    </td>
                    <td className="px-3 py-2.5">{accountName(transaction.accountId)}</td>
                    <td className="px-3 py-2.5">{categoryName(transaction.categoryId)}</td>
                    <td className="px-3 py-2.5 text-right">
                      <Amount minor={transaction.amount} currency={transaction.currency} />
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
        <p className="mt-2.5 text-sm">
          <Link to="/transactions" className="text-primary hover:underline">
            View all transactions →
          </Link>
        </p>
      </section>
    </div>
  )
}
