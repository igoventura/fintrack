import { useCallback, useEffect, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { api, type Account } from '@/lib/api'

import { accountTypeLabel, formatMoney } from './money'

type Phase<T> =
  { phase: 'loading' } | { phase: 'ok'; data: T } | { phase: 'error'; message: string }

function messageOf(error: unknown): string {
  return error instanceof Error ? error.message : 'unknown error'
}

export function AccountDetailPage() {
  const { id = '' } = useParams()
  const navigate = useNavigate()
  const [state, setState] = useState<Phase<Account>>({ phase: 'loading' })
  const [confirming, setConfirming] = useState(false)
  const [deleting, setDeleting] = useState(false)
  const [actionError, setActionError] = useState<string | null>(null)

  const load = useCallback(() => {
    api.accounts
      .get(id)
      .then((account) => setState({ phase: 'ok', data: account }))
      .catch((error: unknown) => setState({ phase: 'error', message: messageOf(error) }))
  }, [id])

  useEffect(() => {
    load()
  }, [load])

  async function handleDelete() {
    setDeleting(true)
    setActionError(null)
    try {
      await api.accounts.remove(id)
      navigate('/accounts', { replace: true })
    } catch (error) {
      setActionError(messageOf(error))
      setDeleting(false)
    }
  }

  if (state.phase === 'loading') {
    return <p className="text-sm text-muted-foreground">Loading account…</p>
  }

  if (state.phase === 'error') {
    return (
      <div className="space-y-4">
        <p className="text-sm text-destructive">{state.message}</p>
        <Button asChild variant="outline">
          <Link to="/accounts">Back to accounts</Link>
        </Button>
      </div>
    )
  }

  const account = state.data
  const card = account.type === 'credit_card' ? account.creditCard : null

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <Link to="/accounts" className="text-sm text-muted-foreground hover:underline">
            ← Accounts
          </Link>
          <h1 className="mt-1 text-2xl font-semibold tracking-tight">{account.name}</h1>
          <div className="mt-2 flex flex-wrap items-center gap-2">
            <Badge variant="outline">{accountTypeLabel(account.type)}</Badge>
            <Badge variant={account.source === 'synced' ? 'secondary' : 'outline'}>
              {account.source}
            </Badge>
            <Badge variant={account.status === 'active' ? 'secondary' : 'outline'}>
              {account.status}
            </Badge>
            <span className="text-sm text-muted-foreground">
              {account.currency}
              {account.institution ? ` · ${account.institution}` : ''}
            </span>
          </div>
        </div>
        <div className="flex items-center gap-2">
          <Button asChild variant="outline">
            <Link to={`/accounts/${account.id}/edit`}>Edit</Link>
          </Button>
          {confirming ? (
            <>
              <Button variant="ghost" onClick={() => setConfirming(false)} disabled={deleting}>
                Cancel
              </Button>
              <Button variant="destructive" onClick={() => void handleDelete()} disabled={deleting}>
                {deleting ? 'Deleting…' : 'Delete account'}
              </Button>
            </>
          ) : (
            <Button variant="destructive" onClick={() => setConfirming(true)}>
              Delete
            </Button>
          )}
        </div>
      </div>

      {actionError ? (
        <p className="text-sm text-destructive" role="alert">
          {actionError}
        </p>
      ) : null}

      <div className="grid gap-4 sm:grid-cols-3">
        <Card size="sm">
          <CardHeader>
            <CardDescription>
              {account.type === 'credit_card' ? 'Balance (debt)' : 'Balance'}
            </CardDescription>
            <CardTitle className="text-xl tabular-nums">
              {formatMoney(account.balance, account.currency)}
            </CardTitle>
          </CardHeader>
        </Card>
        <Card size="sm">
          <CardHeader>
            <CardDescription>Credit limit</CardDescription>
            <CardTitle className="text-xl tabular-nums">
              {account.creditLimit == null
                ? '—'
                : formatMoney(account.creditLimit, account.currency)}
            </CardTitle>
          </CardHeader>
        </Card>
        <Card size="sm">
          <CardHeader>
            <CardDescription>Account number</CardDescription>
            <CardTitle className="text-base">{account.accountNumber ?? '—'}</CardTitle>
          </CardHeader>
        </Card>
      </div>

      {account.type === 'credit_card' ? (
        <Card>
          <CardHeader>
            <CardTitle>Credit card</CardTitle>
            <CardDescription>
              {card
                ? 'Read-only fields synced from the connected provider.'
                : 'No provider data yet. The limit above is managed manually.'}
            </CardDescription>
          </CardHeader>
          {card ? (
            <CardContent>
              <dl className="grid gap-x-6 gap-y-2 text-sm sm:grid-cols-2">
                <div className="flex justify-between gap-3 border-b py-1.5">
                  <dt className="text-muted-foreground">Brand</dt>
                  <dd>{card.brand ?? '—'}</dd>
                </div>
                <div className="flex justify-between gap-3 border-b py-1.5">
                  <dt className="text-muted-foreground">Level</dt>
                  <dd>{card.level ?? '—'}</dd>
                </div>
                <div className="flex justify-between gap-3 border-b py-1.5">
                  <dt className="text-muted-foreground">Limit</dt>
                  <dd className="tabular-nums">
                    {card.limit == null ? '—' : formatMoney(card.limit, account.currency)}
                  </dd>
                </div>
                <div className="flex justify-between gap-3 border-b py-1.5">
                  <dt className="text-muted-foreground">Available limit</dt>
                  <dd className="tabular-nums">
                    {card.availableLimit == null
                      ? '—'
                      : formatMoney(card.availableLimit, account.currency)}
                  </dd>
                </div>
                <div className="flex justify-between gap-3 border-b py-1.5">
                  <dt className="text-muted-foreground">Closing date</dt>
                  <dd>{card.closeDate ?? '—'}</dd>
                </div>
                <div className="flex justify-between gap-3 border-b py-1.5">
                  <dt className="text-muted-foreground">Due date</dt>
                  <dd>{card.dueDate ?? '—'}</dd>
                </div>
                <div className="flex justify-between gap-3 border-b py-1.5">
                  <dt className="text-muted-foreground">Minimum payment</dt>
                  <dd className="tabular-nums">
                    {card.minimumPayment == null
                      ? '—'
                      : formatMoney(card.minimumPayment, account.currency)}
                  </dd>
                </div>
              </dl>
            </CardContent>
          ) : null}
        </Card>
      ) : null}
    </div>
  )
}
