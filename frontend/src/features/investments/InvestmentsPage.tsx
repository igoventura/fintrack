import { useCallback, useEffect, useState } from 'react'

import { Badge } from '@/components/ui/badge'
import { Card, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { api, type Investment } from '@/lib/api'
import { formatMoney } from '@/lib/money'

import { useSpace } from '@/features/households/SpaceContext'
import { Amount } from '@/features/transactions/display'

type LoadState =
  { phase: 'loading' } | { phase: 'ok'; data: Investment[] } | { phase: 'error'; message: string }

function messageOf(error: unknown): string {
  return error instanceof Error ? error.message : 'unknown error'
}

function investmentBadgeClass(value: string): string {
  const key = value.toLowerCase()
  if (key === 'fixed_income' || key === 'cdb') {
    return 'border-transparent bg-emerald-50 text-emerald-700 dark:bg-emerald-500/15 dark:text-emerald-400'
  }
  if (key === 'mutual_fund' || key === 'investment_fund') {
    return 'border-transparent bg-amber-50 text-amber-700 dark:bg-amber-500/15 dark:text-amber-400'
  }
  if (key === 'etf' || key === 'equity' || key === 'real_estate_fund') {
    return 'border-transparent bg-indigo-50 text-indigo-700 dark:bg-indigo-500/15 dark:text-indigo-400'
  }
  if (key === 'security' || key === 'pgbl' || key === 'retirement') {
    return 'border-transparent bg-violet-50 text-violet-700 dark:bg-violet-500/15 dark:text-violet-400'
  }
  return 'border-transparent bg-secondary text-secondary-foreground'
}

export function InvestmentsPage() {
  const { activeSpace, scopeQuery } = useSpace()
  const [state, setState] = useState<LoadState>({ phase: 'loading' })

  const load = useCallback(() => {
    api.investments
      .list({ ...scopeQuery, limit: 200 })
      .then((page) => setState({ phase: 'ok', data: page.data }))
      .catch((error: unknown) => setState({ phase: 'error', message: messageOf(error) }))
  }, [scopeQuery])

  useEffect(() => {
    load()
  }, [load])

  const investments = state.phase === 'ok' ? state.data : []

  const byCurrency = new Map<string, { amount: number; balance: number; count: number }>()
  for (const inv of investments) {
    const entry = byCurrency.get(inv.currency) ?? { amount: 0, balance: 0, count: 0 }
    entry.amount += inv.amount
    entry.balance += inv.balance
    entry.count += 1
    byCurrency.set(inv.currency, entry)
  }

  return (
    <div>
      <header className="mb-[18px]">
        <h1 className="text-[22px] font-semibold tracking-tight">Investments</h1>
        <p className="mt-1 flex flex-wrap items-center gap-1.5 text-sm text-muted-foreground">
          <Badge className="border-transparent bg-[#eef2ff] text-[#4f46e5]">
            {activeSpace.label}
          </Badge>
          <span>— positions synced from your connected accounts (read-only).</span>
        </p>
      </header>

      {state.phase === 'loading' ? (
        <p className="text-sm text-muted-foreground">Loading investments…</p>
      ) : state.phase === 'error' ? (
        <p className="text-sm text-destructive">{state.message}</p>
      ) : (
        <>
          <div className="mb-5 grid gap-3.5 sm:grid-cols-2 lg:grid-cols-4">
            {byCurrency.size === 0 ? (
              <Card size="sm">
                <CardHeader>
                  <CardDescription>No investments</CardDescription>
                  <CardTitle className="text-xl">—</CardTitle>
                </CardHeader>
              </Card>
            ) : (
              Array.from(byCurrency.entries()).flatMap(([currency, totals]) => [
                <Card key={`${currency}-invested`} size="sm">
                  <CardHeader>
                    <CardDescription>Invested · {currency}</CardDescription>
                    <CardTitle className="text-xl tabular-nums">
                      {formatMoney(totals.amount, currency)}
                    </CardTitle>
                    <p className="text-xs text-muted-foreground">{totals.count} position(s)</p>
                  </CardHeader>
                </Card>,
                <Card key={`${currency}-current`} size="sm">
                  <CardHeader>
                    <CardDescription>Current value · {currency}</CardDescription>
                    <CardTitle className="text-xl tabular-nums">
                      {formatMoney(totals.balance, currency)}
                    </CardTitle>
                    <p className="text-xs text-muted-foreground">
                      <Amount minor={totals.balance - totals.amount} currency={currency} /> all-time
                    </p>
                  </CardHeader>
                </Card>,
              ])
            )}
          </div>

          <section className="mt-6">
            <h2 id="positions-heading" className="mb-2.5 text-[15px] font-semibold tracking-tight">
              Positions
            </h2>
            <div
              tabIndex={0}
              role="region"
              aria-labelledby="positions-heading"
              className="overflow-x-auto rounded-[10px] border border-border bg-card shadow-sm"
            >
              <table className="w-full min-w-[560px] text-sm">
                <thead className="bg-muted text-left text-[11px] tracking-[0.04em] text-muted-foreground uppercase">
                  <tr>
                    <th className="px-3 py-2.5 font-semibold">Name</th>
                    <th className="px-3 py-2.5 font-semibold">Type</th>
                    <th className="px-3 py-2.5 font-semibold">Code / ISIN</th>
                    <th className="px-3 py-2.5 text-right font-semibold">Qty</th>
                    <th className="px-3 py-2.5 text-right font-semibold">Invested</th>
                    <th className="px-3 py-2.5 text-right font-semibold">Current</th>
                    <th className="px-3 py-2.5 text-right font-semibold">Gain/Loss</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-border">
                  {investments.length === 0 ? (
                    <tr>
                      <td
                        colSpan={7}
                        className="px-3 py-6 text-center text-sm text-muted-foreground"
                      >
                        No investments in this space.
                      </td>
                    </tr>
                  ) : (
                    investments.map((inv) => {
                      const gain = inv.balance - inv.amount
                      return (
                        <tr key={inv.id} className="align-middle hover:bg-muted/60">
                          <td className="px-3 py-2.5 font-medium">{inv.name}</td>
                          <td className="px-3 py-2.5">
                            <div className="flex flex-wrap gap-1">
                              <Badge variant="outline" className={investmentBadgeClass(inv.type)}>
                                {inv.type}
                              </Badge>
                              {inv.subtype ? (
                                <Badge
                                  variant="outline"
                                  className={investmentBadgeClass(inv.subtype)}
                                >
                                  {inv.subtype}
                                </Badge>
                              ) : null}
                            </div>
                          </td>
                          <td className="px-3 py-2.5 text-muted-foreground">
                            {inv.code || inv.isin || '—'}
                          </td>
                          <td className="px-3 py-2.5 text-right tabular-nums">
                            {inv.quantity != null ? String(inv.quantity) : '—'}
                          </td>
                          <td className="px-3 py-2.5 text-right tabular-nums">
                            {formatMoney(inv.amount, inv.currency)}
                          </td>
                          <td className="px-3 py-2.5 text-right tabular-nums">
                            {formatMoney(inv.balance, inv.currency)}
                          </td>
                          <td className="px-3 py-2.5 text-right">
                            <Amount minor={gain} currency={inv.currency} />
                          </td>
                        </tr>
                      )
                    })
                  )}
                </tbody>
              </table>
            </div>
          </section>
        </>
      )}
    </div>
  )
}
