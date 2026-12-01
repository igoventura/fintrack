import { useCallback, useEffect, useState } from 'react'
import { Link } from 'react-router-dom'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { api, type Account } from '@/lib/api'
import { accountTypeLabel } from '@/lib/money'

import { useSpace } from '@/features/households/SpaceContext'
import { Amount } from '@/features/transactions/display'

type Phase<T> =
  { phase: 'loading' } | { phase: 'ok'; data: T } | { phase: 'error'; message: string }

function messageOf(error: unknown): string {
  return error instanceof Error ? error.message : 'unknown error'
}

function accountTypeBadgeClass(type: Account['type']): string {
  if (type === 'checking') {
    return 'border-transparent bg-emerald-50 text-emerald-700 dark:bg-emerald-500/15 dark:text-emerald-400'
  }
  return 'border-transparent bg-secondary text-secondary-foreground'
}

function accountStatusBadgeClass(status: Account['status']): string {
  if (status === 'active') {
    return 'border-transparent bg-emerald-50 text-emerald-700 dark:bg-emerald-500/15 dark:text-emerald-400'
  }
  return 'border-transparent bg-secondary text-secondary-foreground'
}

function accountSourceBadgeClass(source: Account['source']): string {
  if (source === 'synced') {
    return 'border-transparent bg-indigo-50 text-indigo-700 dark:bg-indigo-500/15 dark:text-indigo-400'
  }
  return 'border-transparent bg-secondary text-secondary-foreground'
}

export function AccountsPage() {
  const { activeSpace, canManageSpace, scopeQuery } = useSpace()
  const [state, setState] = useState<Phase<Account[]>>({ phase: 'loading' })
  const [confirmingId, setConfirmingId] = useState<string | null>(null)
  const [pendingId, setPendingId] = useState<string | null>(null)
  const [actionError, setActionError] = useState<string | null>(null)

  const load = useCallback(() => {
    api.accounts
      .list({ ...scopeQuery, limit: 200 })
      .then((page) => setState({ phase: 'ok', data: page.data }))
      .catch((error: unknown) => setState({ phase: 'error', message: messageOf(error) }))
  }, [scopeQuery])

  useEffect(() => {
    load()
  }, [load])

  async function handleDelete(id: string) {
    setPendingId(id)
    setActionError(null)
    try {
      await api.accounts.remove(id)
      setState((previous) =>
        previous.phase === 'ok'
          ? { phase: 'ok', data: previous.data.filter((account) => account.id !== id) }
          : previous,
      )
      setConfirmingId(null)
    } catch (error) {
      setActionError(messageOf(error))
    } finally {
      setPendingId(null)
    }
  }

  return (
    <div>
      <header className="mb-[18px]">
        <h1 className="text-[22px] font-semibold tracking-tight">Accounts</h1>
        <p className="mt-1 flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
          <Badge className="border-transparent bg-[#eef2ff] text-[#4f46e5]">
            {activeSpace.label}
          </Badge>
          <span>— accounts in your selected space.</span>
        </p>
      </header>

      <div className="mb-4 flex flex-wrap items-center gap-2">
        {canManageSpace ? (
          <Button asChild size="lg">
            <Link to="/accounts/new">New account</Link>
          </Button>
        ) : (
          <>
            <Button
              size="lg"
              disabled
              title="Only household owners and admins can manage shared accounts"
            >
              New account
            </Button>
            <span className="text-xs text-muted-foreground">
              Only household owners and admins can add, edit or delete shared accounts.
            </span>
          </>
        )}
      </div>

      {actionError ? (
        <p className="mb-4 text-sm text-destructive" role="alert">
          {actionError}
        </p>
      ) : null}

      {state.phase === 'loading' ? (
        <p className="text-sm text-muted-foreground">Loading accounts…</p>
      ) : state.phase === 'error' ? (
        <Card>
          <CardContent className="space-y-3 pt-0">
            <p className="text-sm text-destructive">{state.message}</p>
            <Button variant="outline" onClick={load}>
              Try again
            </Button>
          </CardContent>
        </Card>
      ) : state.data.length === 0 ? (
        <Card>
          <CardContent className="space-y-3 pt-0">
            <p className="text-sm text-muted-foreground">
              No accounts yet in this space.
              {canManageSpace ? ' Add a checking account or a credit card to get started.' : ''}
            </p>
            {canManageSpace ? (
              <Button asChild>
                <Link to="/accounts/new">Add your first account</Link>
              </Button>
            ) : null}
          </CardContent>
        </Card>
      ) : (
        <div
          tabIndex={0}
          role="region"
          aria-label="Accounts"
          className="overflow-x-auto rounded-[10px] border border-border bg-card shadow-sm"
        >
          <table className="w-full min-w-[640px] text-sm">
            <thead className="bg-muted text-left text-[11px] tracking-[0.04em] text-muted-foreground uppercase">
              <tr>
                <th className="px-3 py-2.5 font-semibold">Name</th>
                <th className="px-3 py-2.5 font-semibold">Type</th>
                <th className="px-3 py-2.5 font-semibold">Currency</th>
                <th className="px-3 py-2.5 text-right font-semibold">Balance</th>
                <th className="px-3 py-2.5 font-semibold">Source</th>
                <th className="px-3 py-2.5 font-semibold">Status</th>
                <th className="px-3 py-2.5 text-right font-semibold">
                  <span className="sr-only">Actions</span>
                </th>
              </tr>
            </thead>
            <tbody className="divide-y divide-border">
              {state.data.map((account) => (
                <tr key={account.id} className="align-middle hover:bg-muted/60">
                  <td className="px-3 py-2.5">
                    <Link
                      to={`/accounts/${account.id}`}
                      className="font-medium text-primary hover:underline"
                    >
                      {account.name}
                    </Link>
                    {account.institution ? (
                      <p className="text-xs text-muted-foreground">{account.institution}</p>
                    ) : null}
                  </td>
                  <td className="px-3 py-2.5">
                    <Badge variant="outline" className={accountTypeBadgeClass(account.type)}>
                      {accountTypeLabel(account.type)}
                    </Badge>
                  </td>
                  <td className="px-3 py-2.5">{account.currency}</td>
                  <td className="px-3 py-2.5 text-right">
                    <Amount minor={account.balance} currency={account.currency} />
                  </td>
                  <td className="px-3 py-2.5">
                    <Badge variant="outline" className={accountSourceBadgeClass(account.source)}>
                      {account.source === 'synced' ? 'Synced' : 'Manual'}
                    </Badge>
                  </td>
                  <td className="px-3 py-2.5">
                    <Badge variant="outline" className={accountStatusBadgeClass(account.status)}>
                      {account.status}
                    </Badge>
                  </td>
                  <td className="px-3 py-2.5">
                    <div className="flex items-center justify-end gap-1">
                      {!canManageSpace ? null : confirmingId === account.id ? (
                        <>
                          <Button
                            size="sm"
                            variant="ghost"
                            onClick={() => setConfirmingId(null)}
                            disabled={pendingId === account.id}
                          >
                            Cancel
                          </Button>
                          <Button
                            size="sm"
                            variant="destructive"
                            onClick={() => void handleDelete(account.id)}
                            disabled={pendingId === account.id}
                          >
                            {pendingId === account.id ? 'Deleting…' : 'Confirm'}
                          </Button>
                        </>
                      ) : (
                        <>
                          <Button asChild size="sm" variant="ghost">
                            <Link to={`/accounts/${account.id}/edit`}>Edit</Link>
                          </Button>
                          <Button
                            size="sm"
                            variant="ghost"
                            className="text-destructive hover:bg-destructive/10 hover:text-destructive"
                            onClick={() => {
                              setActionError(null)
                              setConfirmingId(account.id)
                            }}
                          >
                            Delete
                          </Button>
                        </>
                      )}
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  )
}
