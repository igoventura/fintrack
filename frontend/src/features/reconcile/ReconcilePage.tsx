import { useCallback, useEffect, useState } from 'react'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { api, type ReconciliationMatch, type Transaction } from '@/lib/api'
import { formatMoney } from '@/lib/money'

import { useSpace } from '@/features/households/SpaceContext'
import { Amount } from '@/features/transactions/display'

interface ReconcileData {
  suggestions: ReconciliationMatch[]
  unmatched: Transaction[]
  matched: ReconciliationMatch[]
  ignored: ReconciliationMatch[]
  manualTxs: Transaction[]
}

type LoadState =
  { phase: 'loading' } | { phase: 'ok'; data: ReconcileData } | { phase: 'error'; message: string }

function messageOf(error: unknown): string {
  return error instanceof Error ? error.message : 'unknown error'
}

const selectClass =
  'h-8 w-[190px] max-w-full rounded-lg border border-input bg-transparent px-2.5 text-sm outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 disabled:opacity-50'

export function ReconcilePage() {
  const { activeSpace } = useSpace()
  return <ReconcileView key={activeSpace.key} />
}

function ReconcileView() {
  const { activeSpace, scopeQuery } = useSpace()
  const [state, setState] = useState<LoadState>({ phase: 'loading' })
  const [selectedManual, setSelectedManual] = useState<Record<string, string>>({})
  const [busyId, setBusyId] = useState<string | null>(null)
  const [actionError, setActionError] = useState<string | null>(null)

  const load = useCallback(() => {
    Promise.all([
      api.reconcile.listSuggestions({ ...scopeQuery, limit: 200 }),
      api.reconcile.listUnmatched({ ...scopeQuery, limit: 200 }),
      api.reconcile.listMatches({ ...scopeQuery, status: 'matched', limit: 200 }),
      api.reconcile.listMatches({ ...scopeQuery, status: 'ignored', limit: 200 }),
      api.transactions.list({ ...scopeQuery, limit: 200 }),
    ])
      .then(([sugPage, unmPage, matPage, ignPage, txPage]) => {
        const matchedManualIds = new Set(
          matPage.data.map((m) => m.manualTransactionId).filter((id): id is string => Boolean(id)),
        )
        const manualTxs = txPage.data.filter(
          (t) =>
            t.source === 'manual' &&
            t.type !== 'transfer' &&
            t.status !== 'scheduled' &&
            !matchedManualIds.has(t.id),
        )
        setState({
          phase: 'ok',
          data: {
            suggestions: sugPage.data,
            unmatched: unmPage.data,
            matched: matPage.data,
            ignored: ignPage.data,
            manualTxs,
          },
        })
      })
      .catch((error: unknown) => setState({ phase: 'error', message: messageOf(error) }))
  }, [scopeQuery])

  useEffect(() => {
    load()
  }, [load])

  async function runAction(id: string, fn: () => Promise<unknown>) {
    setActionError(null)
    setBusyId(id)
    try {
      await fn()
      load()
    } catch (error: unknown) {
      setActionError(messageOf(error))
    } finally {
      setBusyId(null)
    }
  }

  return (
    <div>
      <header className="mb-[18px]">
        <h1 className="text-[22px] font-semibold tracking-tight">Reconcile</h1>
        <p className="mt-1 flex flex-wrap items-center gap-1.5 text-sm text-muted-foreground">
          <Badge className="border-transparent bg-[#eef2ff] text-[#4f46e5]">
            {activeSpace.label}
          </Badge>
          <span>— match synced transactions against your manual entries.</span>
        </p>
      </header>

      {actionError && (
        <div
          role="alert"
          className="mb-4 rounded-lg border border-destructive/30 bg-destructive/10 px-3.5 py-2.5 text-sm text-destructive"
        >
          {actionError}
        </div>
      )}

      {state.phase === 'loading' ? (
        <p className="text-sm text-muted-foreground">Loading reconciliation…</p>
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
        <div className="space-y-6">
          <section>
            <h2 className="mb-2.5 text-[15px] font-semibold">
              Suggestions ({state.data.suggestions.length})
            </h2>
            <div className="rounded-[10px] border border-border bg-card shadow-sm">
              {state.data.suggestions.length === 0 ? (
                <p className="px-4 py-6 text-center text-sm text-muted-foreground">
                  No suggestions — everything is matched.
                </p>
              ) : (
                <ul className="divide-y divide-border">
                  {state.data.suggestions.map((m) => (
                    <li key={m.id} className="flex flex-wrap items-center gap-3 px-3.5 py-3">
                      <div className="min-w-0 flex-1">
                        <div className="flex flex-wrap items-center gap-1.5 text-sm font-semibold">
                          <span>{m.manual?.description || 'Manual'}</span>
                          {m.manual && (
                            <Amount minor={m.manual.amount} currency={m.manual.currency} />
                          )}
                        </div>
                        <div className="text-xs text-muted-foreground">
                          manual · {m.manual?.date ?? '—'} ↔ synced · {m.synced?.date ?? '—'} ·{' '}
                          {m.method} · {Math.round(m.confidence * 100)}%
                        </div>
                      </div>
                      <Button
                        size="sm"
                        disabled={busyId !== null}
                        onClick={() => void runAction(m.id, () => api.reconcile.confirmMatch(m.id))}
                      >
                        Confirm match
                      </Button>
                      <Button
                        size="sm"
                        variant="ghost"
                        className="text-destructive hover:bg-destructive/10 hover:text-destructive"
                        disabled={busyId !== null}
                        onClick={() =>
                          void runAction(m.syncedTransactionId, () =>
                            api.reconcile.ignore(m.syncedTransactionId),
                          )
                        }
                      >
                        Ignore
                      </Button>
                    </li>
                  ))}
                </ul>
              )}
            </div>
          </section>

          <section>
            <h2 className="mb-2.5 text-[15px] font-semibold">
              Unmatched synced transactions ({state.data.unmatched.length})
            </h2>
            <div className="rounded-[10px] border border-border bg-card shadow-sm">
              {state.data.unmatched.length === 0 ? (
                <p className="px-4 py-6 text-center text-sm text-muted-foreground">
                  No unmatched synced transactions.
                </p>
              ) : (
                <ul className="divide-y divide-border">
                  {state.data.unmatched.map((t) => {
                    const chosen = selectedManual[t.id] ?? ''
                    const subtitle = `${t.date} · synced${t.externalId ? ` · externalId ${t.externalId}` : ''}`
                    return (
                      <li key={t.id} className="flex flex-wrap items-center gap-3 px-3.5 py-3">
                        <div className="min-w-[220px] flex-1">
                          <div className="flex items-baseline gap-1.5 text-sm font-semibold">
                            <span className="truncate">{t.description || '—'}</span>
                            <span className="shrink-0">
                              <Amount minor={t.amount} currency={t.currency} />
                            </span>
                          </div>
                          <div className="truncate text-xs text-muted-foreground" title={subtitle}>
                            {subtitle}
                          </div>
                        </div>
                        <div className="flex flex-wrap items-center gap-2">
                          <select
                            aria-label={`Match ${t.description || 'synced transaction'} to manual transaction`}
                            className={selectClass}
                            value={chosen}
                            disabled={busyId !== null}
                            onChange={(event) =>
                              setSelectedManual((prev) => ({
                                ...prev,
                                [t.id]: event.target.value,
                              }))
                            }
                          >
                            <option value="">Match to manual…</option>
                            {state.data.manualTxs.map((mt) => (
                              <option key={mt.id} value={mt.id}>
                                {mt.description || 'tx'} · {formatMoney(mt.amount, mt.currency)}
                              </option>
                            ))}
                          </select>
                          <Button
                            size="sm"
                            variant="outline"
                            disabled={!chosen || busyId !== null}
                            onClick={() =>
                              void runAction(t.id, () => api.reconcile.matchManual(t.id, chosen))
                            }
                          >
                            Match
                          </Button>
                          <Button
                            size="sm"
                            variant="ghost"
                            className="text-destructive hover:bg-destructive/10 hover:text-destructive"
                            disabled={busyId !== null}
                            onClick={() => void runAction(t.id, () => api.reconcile.ignore(t.id))}
                          >
                            Ignore
                          </Button>
                        </div>
                      </li>
                    )
                  })}
                </ul>
              )}
            </div>
          </section>

          <section>
            <h2 className="mb-2.5 text-[15px] font-semibold">
              Matched ({state.data.matched.length})
            </h2>
            <div className="rounded-[10px] border border-border bg-card shadow-sm">
              {state.data.matched.length === 0 ? (
                <p className="px-4 py-6 text-center text-sm text-muted-foreground">
                  No confirmed matches yet.
                </p>
              ) : (
                <ul className="divide-y divide-border">
                  {state.data.matched.map((m) => (
                    <li key={m.id} className="flex flex-wrap items-center gap-3 px-3.5 py-3">
                      <div className="min-w-0 flex-1">
                        <div className="text-sm font-semibold">
                          {m.manual?.description || 'Manual'} ↔ {m.synced?.description || 'Synced'}
                        </div>
                        <div className="flex flex-wrap items-center gap-1 text-xs text-muted-foreground">
                          {m.synced && (
                            <Amount minor={m.synced.amount} currency={m.synced.currency} />
                          )}
                          <span>· {m.method}</span>
                        </div>
                      </div>
                      <Badge
                        variant="outline"
                        className="border-transparent bg-emerald-50 text-emerald-700 dark:bg-emerald-500/15 dark:text-emerald-400"
                      >
                        matched
                      </Badge>
                    </li>
                  ))}
                </ul>
              )}
            </div>
          </section>

          <section>
            <h2 className="mb-2.5 text-[15px] font-semibold">
              Ignored ({state.data.ignored.length})
            </h2>
            <div className="rounded-[10px] border border-border bg-card shadow-sm">
              {state.data.ignored.length === 0 ? (
                <p className="px-4 py-6 text-center text-sm text-muted-foreground">
                  No ignored transactions.
                </p>
              ) : (
                <ul className="divide-y divide-border">
                  {state.data.ignored.map((m) => (
                    <li key={m.id} className="flex flex-wrap items-center gap-3 px-3.5 py-3">
                      <div className="min-w-0 flex-1">
                        <div className="flex flex-wrap items-center gap-1.5 text-sm font-semibold">
                          <span>{m.synced?.description || '—'}</span>
                          {m.synced && (
                            <Amount minor={m.synced.amount} currency={m.synced.currency} />
                          )}
                        </div>
                        <div className="text-xs text-muted-foreground">
                          {m.synced?.date ?? '—'} · ignored — excluded from reconciliation
                        </div>
                      </div>
                      <Button
                        size="sm"
                        variant="outline"
                        disabled={busyId !== null}
                        onClick={() =>
                          void runAction(m.syncedTransactionId, () =>
                            api.reconcile.unignore(m.syncedTransactionId),
                          )
                        }
                      >
                        Unignore
                      </Button>
                    </li>
                  ))}
                </ul>
              )}
            </div>
          </section>
        </div>
      )}
    </div>
  )
}
