import { useEffect, useState, type FormEvent } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'

import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { api, type Account, type Category, type TxInput, type TxStatus } from '@/lib/api'
import { minorToInput, parseMoneyToMinor } from '@/lib/money'

import { useSpace } from '@/features/households/SpaceContext'

const STATUSES: TxStatus[] = ['posted', 'pending', 'scheduled']

interface FormState {
  accountId: string
  type: 'income' | 'expense'
  amount: string
  date: string
  description: string
  categoryId: string
  status: TxStatus
  note: string
  tags: string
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

export function TransactionFormPage() {
  const { activeSpace } = useSpace()
  return <TransactionFormView key={activeSpace.key} />
}

function TransactionFormView() {
  const { id } = useParams()
  const editing = Boolean(id)
  const navigate = useNavigate()
  const { scopeQuery } = useSpace()

  const [form, setForm] = useState<FormState>({
    accountId: '',
    type: 'income',
    amount: '',
    date: today(),
    description: '',
    categoryId: '',
    status: 'posted',
    note: '',
    tags: '',
  })
  const [accounts, setAccounts] = useState<Account[]>([])
  const [categories, setCategories] = useState<Category[]>([])
  const [loading, setLoading] = useState(true)
  const [loadError, setLoadError] = useState<string | null>(null)
  const [transferLeg, setTransferLeg] = useState(false)
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    const transactionPromise = id ? api.transactions.get(id) : Promise.resolve(null)
    Promise.all([
      api.accounts.list({ ...scopeQuery, limit: 200 }),
      api.categories.list({ ...scopeQuery, limit: 200 }),
      transactionPromise,
    ])
      .then(([accountPage, categoryPage, transaction]) => {
        setAccounts(accountPage.data)
        setCategories(categoryPage.data)
        if (transaction) {
          if (transaction.transferId) {
            setTransferLeg(true)
            setLoading(false)
            return
          }
          setForm({
            accountId: transaction.accountId,
            type: transaction.type === 'income' ? 'income' : 'expense',
            amount: minorToInput(Math.abs(transaction.amount)),
            date: transaction.date,
            description: transaction.description ?? '',
            categoryId: transaction.categoryId ?? '',
            status: transaction.status,
            note: transaction.note ?? '',
            tags: transaction.tags.join(', '),
          })
        } else if (accountPage.data.length > 0) {
          const first = accountPage.data[0]
          setForm((previous) => ({ ...previous, accountId: first.id }))
        }
        setLoading(false)
      })
      .catch((loadFailure: unknown) => {
        setLoadError(messageOf(loadFailure))
        setLoading(false)
      })
  }, [id, scopeQuery])

  function update<K extends keyof FormState>(key: K, value: FormState[K]) {
    setForm((previous) => ({ ...previous, [key]: value }))
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setError(null)

    if (!form.accountId) {
      setError('Pick an account first.')
      return
    }
    if (!form.date) {
      setError('Date is required.')
      return
    }

    const parsed = parseMoneyToMinor(form.amount)
    if (parsed === null) {
      setError('Amount must be a number with up to 2 decimal places.')
      return
    }
    const magnitude = Math.abs(parsed)
    if (magnitude === 0) {
      setError('Amount must not be zero.')
      return
    }

    const input: TxInput = {
      accountId: form.accountId,
      amount: form.type === 'expense' ? -magnitude : magnitude,
      date: form.date,
      description: form.description.trim() || null,
      categoryId: form.categoryId || null,
      type: form.type,
      status: form.status,
      note: form.note.trim() || null,
      tags: form.tags
        .split(',')
        .map((tag) => tag.trim())
        .filter(Boolean),
    }

    setSubmitting(true)
    try {
      if (editing && id) {
        await api.transactions.update(id, input)
      } else {
        await api.transactions.create(input)
      }
      navigate('/transactions')
    } catch (submitFailure) {
      setError(messageOf(submitFailure))
      setSubmitting(false)
    }
  }

  if (loading) {
    return <p className="text-sm text-muted-foreground">Loading transaction…</p>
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

  if (transferLeg) {
    return (
      <div className="space-y-4">
        <p className="text-sm text-muted-foreground">
          This transaction is one leg of a transfer. Delete the transfer from the transactions list
          instead of editing it here.
        </p>
        <Button asChild variant="outline">
          <Link to="/transactions">Back to transactions</Link>
        </Button>
      </div>
    )
  }

  const selectedAccount = accounts.find((account) => account.id === form.accountId)

  return (
    <div>
      <header className="mb-[18px]">
        <Link to="/transactions" className="text-sm text-muted-foreground hover:underline">
          ← Transactions
        </Link>
        <h1 className="mt-1 text-[22px] font-semibold tracking-tight">
          {editing ? 'Edit transaction' : 'New transaction'}
        </h1>
      </header>

      {accounts.length === 0 ? (
        <Card>
          <CardContent className="space-y-3 pt-0">
            <p className="text-sm text-muted-foreground">
              Transactions live on an account. Add a checking account or credit card first.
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
                  <Label htmlFor="accountId">Account</Label>
                  <select
                    id="accountId"
                    className={selectClass}
                    value={form.accountId}
                    onChange={(event) => update('accountId', event.target.value)}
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
                  <Label htmlFor="type">Type</Label>
                  <select
                    id="type"
                    className={selectClass}
                    value={form.type}
                    onChange={(event) => update('type', event.target.value as FormState['type'])}
                    disabled={submitting}
                  >
                    <option value="income">income</option>
                    <option value="expense">expense</option>
                  </select>
                  <p className="text-xs text-muted-foreground">
                    Moving money between accounts? Use a{' '}
                    <Link to="/transfers/new" className="text-primary hover:underline">
                      transfer
                    </Link>{' '}
                    so both legs stay linked.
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
                  <p className="text-xs text-muted-foreground">
                    Currency: {selectedAccount?.currency ?? '—'} — sign is applied from type (income
                    + / expense −).
                  </p>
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
                  placeholder="Supermarket"
                />
              </div>

              <div className="grid gap-4 sm:grid-cols-2">
                <div className="space-y-1.5">
                  <Label htmlFor="categoryId">Category</Label>
                  <select
                    id="categoryId"
                    className={selectClass}
                    value={form.categoryId}
                    onChange={(event) => update('categoryId', event.target.value)}
                    disabled={submitting}
                  >
                    <option value="">— none —</option>
                    {categories.map((category) => (
                      <option key={category.id} value={category.id}>
                        {category.name}
                      </option>
                    ))}
                  </select>
                </div>
                <div className="space-y-1.5">
                  <Label htmlFor="status">Status</Label>
                  <select
                    id="status"
                    className={selectClass}
                    value={form.status}
                    onChange={(event) => update('status', event.target.value as TxStatus)}
                    disabled={submitting}
                  >
                    {STATUSES.map((status) => (
                      <option key={status} value={status}>
                        {status}
                      </option>
                    ))}
                  </select>
                </div>
              </div>

              <div className="space-y-1.5">
                <Label htmlFor="note">Note</Label>
                <Input
                  id="note"
                  value={form.note}
                  onChange={(event) => update('note', event.target.value)}
                  disabled={submitting}
                />
              </div>
              <div className="space-y-1.5">
                <Label htmlFor="tags">Tags (comma separated)</Label>
                <Input
                  id="tags"
                  value={form.tags}
                  onChange={(event) => update('tags', event.target.value)}
                  disabled={submitting}
                  placeholder="food, weekly"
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
                <Button type="submit" disabled={submitting}>
                  {submitting ? 'Saving…' : editing ? 'Save' : 'Create'}
                </Button>
              </div>
            </form>
          </CardContent>
        </Card>
      )}
    </div>
  )
}
