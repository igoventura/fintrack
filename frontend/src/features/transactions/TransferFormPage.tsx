import { useEffect, useState, type FormEvent } from 'react'
import { Link, useNavigate } from 'react-router-dom'

import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { api, type Account, type TransferInput } from '@/lib/api'
import { parseMoneyToMinor } from '@/lib/money'

import { useSpace } from '@/features/households/SpaceContext'

interface FormState {
  fromAccountId: string
  toAccountId: string
  amount: string
  date: string
  description: string
}

function today(): string {
  const now = new Date()
  const month = String(now.getMonth() + 1).padStart(2, '0')
  const day = String(now.getDate()).padStart(2, '0')
  return `${now.getFullYear()}-${month}-${day}`
}

function messageOf(error: unknown): string {
  return error instanceof Error ? error.message : 'unknown error'
}

const selectClass =
  'h-8 w-full rounded-lg border border-input bg-transparent px-2.5 text-sm outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 disabled:opacity-50'

export function TransferFormPage() {
  const { activeSpace } = useSpace()
  return <TransferFormView key={activeSpace.key} />
}

function TransferFormView() {
  const navigate = useNavigate()
  const { scopeQuery } = useSpace()
  const [accounts, setAccounts] = useState<Account[]>([])
  const [form, setForm] = useState<FormState>({
    fromAccountId: '',
    toAccountId: '',
    amount: '',
    date: today(),
    description: '',
  })
  const [loading, setLoading] = useState(true)
  const [loadError, setLoadError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    api.accounts
      .list({ ...scopeQuery, limit: 200 })
      .then((page) => {
        setAccounts(page.data)
        const first = page.data[0]
        if (first) {
          const target = page.data.find(
            (account) => account.id !== first.id && account.currency === first.currency,
          )
          setForm((previous) => ({
            ...previous,
            fromAccountId: first.id,
            toAccountId: target?.id ?? '',
          }))
        }
        setLoading(false)
      })
      .catch((loadFailure: unknown) => {
        setLoadError(messageOf(loadFailure))
        setLoading(false)
      })
  }, [scopeQuery])

  function updateFrom(accountId: string) {
    const source = accounts.find((account) => account.id === accountId)
    const target = accounts.find(
      (account) => account.id !== accountId && account.currency === source?.currency,
    )
    setForm((previous) => ({
      ...previous,
      fromAccountId: accountId,
      toAccountId: target?.id ?? '',
    }))
  }

  function update<K extends keyof FormState>(key: K, value: FormState[K]) {
    setForm((previous) => ({ ...previous, [key]: value }))
  }

  const source = accounts.find((account) => account.id === form.fromAccountId)
  const currencies = [...new Set(accounts.map((account) => account.currency))]
  const targets = accounts.filter(
    (account) => account.id !== form.fromAccountId && account.currency === source?.currency,
  )

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setError(null)

    if (!form.fromAccountId || !form.toAccountId) {
      setError('Pick two different accounts with the same currency.')
      return
    }
    if (form.fromAccountId === form.toAccountId) {
      setError('Pick two different accounts.')
      return
    }

    const parsed = parseMoneyToMinor(form.amount)
    if (parsed === null || parsed <= 0) {
      setError('Amount must be a positive number with up to 2 decimal places.')
      return
    }

    const input: TransferInput = {
      fromAccountId: form.fromAccountId,
      toAccountId: form.toAccountId,
      amount: parsed,
      date: form.date,
      description: form.description.trim() || null,
    }

    setSubmitting(true)
    try {
      await api.transfers.create(input)
      navigate('/transactions')
    } catch (submitFailure) {
      setError(messageOf(submitFailure))
      setSubmitting(false)
    }
  }

  if (loading) {
    return <p className="text-sm text-muted-foreground">Loading accounts…</p>
  }

  if (loadError) {
    return (
      <div className="space-y-4">
        <p className="text-sm text-destructive">{loadError}</p>
        <Button asChild variant="outline">
          <Link to="/transactions">Back to transactions</Link>
        </Button>
      </div>
    )
  }

  return (
    <div>
      <header className="mb-[18px]">
        <Link to="/transactions" className="text-sm text-muted-foreground hover:underline">
          ← Transactions
        </Link>
        <h1 className="mt-1 text-[22px] font-semibold tracking-tight">New transfer</h1>
        <p className="mt-1 text-sm text-muted-foreground">
          Creates two linked transfer rows atomically. Both accounts must share a currency.
        </p>
      </header>

      {accounts.length < 2 ? (
        <Card>
          <CardContent className="space-y-3 pt-0">
            <p className="text-sm text-muted-foreground">
              A transfer needs at least two accounts in the same currency.
            </p>
            <Button asChild>
              <Link to="/accounts/new">Add an account</Link>
            </Button>
          </CardContent>
        </Card>
      ) : (
        <Card>
          <CardContent>
            <form className="space-y-4" onSubmit={(event) => void handleSubmit(event)}>
              <div className="grid gap-4 sm:grid-cols-2">
                <div className="space-y-1.5">
                  <Label htmlFor="fromAccountId">From account</Label>
                  <select
                    id="fromAccountId"
                    className={selectClass}
                    value={form.fromAccountId}
                    onChange={(event) => updateFrom(event.target.value)}
                    disabled={submitting}
                  >
                    {accounts.map((account) => (
                      <option key={account.id} value={account.id}>
                        {account.name} ({account.currency})
                      </option>
                    ))}
                  </select>
                </div>
                <div className="space-y-1.5">
                  <Label htmlFor="toAccountId">To account</Label>
                  <select
                    id="toAccountId"
                    className={selectClass}
                    value={form.toAccountId}
                    onChange={(event) => update('toAccountId', event.target.value)}
                    disabled={submitting || targets.length === 0}
                  >
                    {targets.length === 0 ? (
                      <option value="">No same-currency account</option>
                    ) : (
                      targets.map((account) => (
                        <option key={account.id} value={account.id}>
                          {account.name} ({account.currency})
                        </option>
                      ))
                    )}
                  </select>
                  <p className="text-xs text-muted-foreground">
                    {targets.length === 0
                      ? 'Add another account in the same currency to transfer.'
                      : `Transfers require matching currencies (${currencies.join(', ')}).`}
                  </p>
                </div>
                <div className="space-y-1.5">
                  <Label htmlFor="amount">Amount</Label>
                  <Input
                    id="amount"
                    inputMode="decimal"
                    required
                    value={form.amount}
                    onChange={(event) => update('amount', event.target.value)}
                    disabled={submitting}
                    placeholder="0.00"
                  />
                </div>
                <div className="space-y-1.5">
                  <Label htmlFor="date">Date</Label>
                  <Input
                    id="date"
                    type="date"
                    required
                    value={form.date}
                    onChange={(event) => update('date', event.target.value)}
                    disabled={submitting}
                  />
                </div>
              </div>

              <div className="space-y-1.5">
                <Label htmlFor="description">Description</Label>
                <Input
                  id="description"
                  value={form.description}
                  onChange={(event) => update('description', event.target.value)}
                  disabled={submitting}
                  placeholder="Transfer"
                />
              </div>

              {error ? (
                <p className="text-sm text-destructive" role="alert">
                  {error}
                </p>
              ) : null}

              <div className="flex items-center justify-end gap-2">
                <Button asChild variant="ghost">
                  <Link to="/transactions">Cancel</Link>
                </Button>
                <Button type="submit" disabled={submitting || targets.length === 0}>
                  {submitting ? 'Creating…' : 'Create transfer'}
                </Button>
              </div>
            </form>
          </CardContent>
        </Card>
      )}
    </div>
  )
}
