import { useCallback, useEffect, useState } from 'react'
import { Link } from 'react-router-dom'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { api, type Account } from '@/lib/api'

import { accountTypeLabel, formatMoney } from './money'

type Phase<T> =
  { phase: 'loading' } | { phase: 'ok'; data: T } | { phase: 'error'; message: string }

function messageOf(error: unknown): string {
  return error instanceof Error ? error.message : 'unknown error'
}

function statusVariant(status: Account['status']) {
  return status === 'active' ? 'secondary' : 'outline'
}

export function AccountsPage() {
  const [state, setState] = useState<Phase<Account[]>>({ phase: 'loading' })
  const [confirmingId, setConfirmingId] = useState<string | null>(null)
  const [pendingId, setPendingId] = useState<string | null>(null)
  const [actionError, setActionError] = useState<string | null>(null)

  const load = useCallback(() => {
    api.accounts
      .list()
      .then((page) => setState({ phase: 'ok', data: page.data }))
      .catch((error: unknown) => setState({ phase: 'error', message: messageOf(error) }))
  }, [])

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
    <div className="space-y-6">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">Accounts</h1>
          <p className="text-sm text-muted-foreground">
            Personal accounts and credit cards. Household sharing arrives in a later part.
          </p>
        </div>
        <Button asChild>
          <Link to="/accounts/new">New account</Link>
        </Button>
      </div>

      {actionError ? (
        <p className="text-sm text-destructive" role="alert">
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
              No accounts yet. Add a checking account or a credit card to get started.
            </p>
            <Button asChild>
              <Link to="/accounts/new">Add your first account</Link>
            </Button>
          </CardContent>
        </Card>
      ) : (
        <div className="overflow-x-auto rounded-xl ring-1 ring-foreground/10">
          <table className="w-full text-sm">
            <thead className="bg-muted/50 text-left text-muted-foreground">
              <tr>
                <th className="px-4 py-3 font-medium">Name</th>
                <th className="px-4 py-3 font-medium">Type</th>
                <th className="px-4 py-3 font-medium">Currency</th>
                <th className="px-4 py-3 text-right font-medium">Balance</th>
                <th className="px-4 py-3 font-medium">Source</th>
                <th className="px-4 py-3 font-medium">Status</th>
                <th className="px-4 py-3 text-right font-medium">Actions</th>
              </tr>
            </thead>
            <tbody className="divide-y">
              {state.data.map((account) => (
                <tr key={account.id} className="align-middle">
                  <td className="px-4 py-3">
                    <Link to={`/accounts/${account.id}`} className="font-medium hover:underline">
                      {account.name}
                    </Link>
                    {account.institution ? (
                      <p className="text-xs text-muted-foreground">{account.institution}</p>
                    ) : null}
                  </td>
                  <td className="px-4 py-3">
                    <Badge variant="outline">{accountTypeLabel(account.type)}</Badge>
                  </td>
                  <td className="px-4 py-3">{account.currency}</td>
                  <td className="px-4 py-3 text-right tabular-nums">
                    {formatMoney(account.balance, account.currency)}
                  </td>
                  <td className="px-4 py-3">
                    <Badge variant={account.source === 'synced' ? 'secondary' : 'outline'}>
                      {account.source}
                    </Badge>
                  </td>
                  <td className="px-4 py-3">
                    <Badge variant={statusVariant(account.status)}>{account.status}</Badge>
                  </td>
                  <td className="px-4 py-3">
                    <div className="flex items-center justify-end gap-2">
                      {confirmingId === account.id ? (
                        <>
                          <span className="text-xs text-muted-foreground">Delete?</span>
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
                            {pendingId === account.id ? 'Deleting…' : 'Delete'}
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
