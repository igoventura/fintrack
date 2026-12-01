import { useEffect, useMemo, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { Plus } from 'lucide-react'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { api, type Account, type Category, type OwnerScopeQuery, type Transaction } from '@/lib/api'
import { accountTypeLabel, formatMoney } from '@/lib/money'
import { currentMonthKey, currentStatementKey, monthPeriod, statementPeriod } from '@/lib/period'

import { useSpace } from '@/features/households/SpaceContext'
import {
  Amount,
  InstallmentBadge,
  TxStatusBadge,
  TxTypeBadge,
} from '@/features/transactions/display'
import { TransactionFilterBar } from '@/features/transactions/TransactionFilterBar'
import { useTxFilters } from '@/features/transactions/useTxFilters'

type Phase<T> =
  { phase: 'loading' } | { phase: 'ok'; data: T } | { phase: 'error'; message: string }

function messageOf(error: unknown): string {
  return error instanceof Error ? error.message : 'unknown error'
}

export function AccountDetailPage() {
  const { id = '' } = useParams()
  const navigate = useNavigate()
  const { activeSpace, canManageSpace, scopeQuery, ownerLabel } = useSpace()
  const [state, setState] = useState<Phase<Account>>({ phase: 'loading' })
  const [confirming, setConfirming] = useState(false)
  const [deleting, setDeleting] = useState(false)
  const [actionError, setActionError] = useState<string | null>(null)

  useEffect(() => {
    api.accounts
      .get(id)
      .then((account) => setState({ phase: 'ok', data: account }))
      .catch((error: unknown) => setState({ phase: 'error', message: messageOf(error) }))
  }, [id])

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
  const inActiveSpace =
    activeSpace.ownerType === 'user'
      ? account.ownerType === 'user'
      : account.ownerType === 'household' && account.ownerHouseholdId === activeSpace.ownerId

  if (!inActiveSpace) {
    return (
      <div className="space-y-4">
        <p className="text-sm text-muted-foreground">Account not found in this space.</p>
        <Button asChild variant="outline">
          <Link to="/accounts">Back to accounts</Link>
        </Button>
      </div>
    )
  }

  const card = account.type === 'credit_card' ? account.creditCard : null
  const accountOwnerText = ownerLabel(account.ownerType, account.ownerHouseholdId)

  return (
    <div>
      <header className="mb-[18px]">
        <Link to="/accounts" className="text-sm text-muted-foreground hover:underline">
          ← Accounts
        </Link>
        <h1 className="mt-1 text-[22px] font-semibold tracking-tight">{account.name}</h1>
        <div className="mt-2 flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
          <Badge variant="outline">{accountTypeLabel(account.type)}</Badge>
          <Badge
            variant="outline"
            className={
              account.source === 'synced'
                ? 'border-transparent bg-indigo-50 text-indigo-700 dark:bg-indigo-500/15 dark:text-indigo-400'
                : 'border-transparent bg-secondary text-secondary-foreground'
            }
          >
            {account.source === 'synced' ? 'Synced' : 'Manual'}
          </Badge>
          <Badge
            variant="outline"
            className={
              account.status === 'active'
                ? 'border-transparent bg-emerald-50 text-emerald-700 dark:bg-emerald-500/15 dark:text-emerald-400'
                : 'border-transparent bg-secondary text-secondary-foreground'
            }
          >
            {account.status}
          </Badge>
          <Badge className="border-transparent bg-[#eef2ff] text-[#4f46e5]">
            {accountOwnerText}
          </Badge>
          <span>
            {account.currency}
            {account.institution ? ` · ${account.institution}` : ''}
          </span>
        </div>
      </header>

      <div className="mb-4 flex flex-wrap items-center gap-2">
        {canManageSpace ? (
          <Button asChild size="lg">
            <Link to={`/accounts/${account.id}/edit`}>Edit</Link>
          </Button>
        ) : null}
        <Button asChild size="lg" variant="outline">
          <Link to="/transactions/new">Add transaction</Link>
        </Button>
        {!canManageSpace ? null : confirming ? (
          <>
            <Button
              size="lg"
              variant="ghost"
              onClick={() => setConfirming(false)}
              disabled={deleting}
            >
              Cancel
            </Button>
            <Button
              size="lg"
              variant="destructive"
              onClick={() => void handleDelete()}
              disabled={deleting}
            >
              {deleting ? 'Deleting…' : 'Delete account'}
            </Button>
          </>
        ) : (
          <Button
            size="lg"
            variant="ghost"
            className="text-destructive hover:bg-destructive/10 hover:text-destructive"
            onClick={() => setConfirming(true)}
          >
            Delete
          </Button>
        )}
      </div>

      {actionError ? (
        <p className="mb-4 text-sm text-destructive" role="alert">
          {actionError}
        </p>
      ) : null}

      <div className="mb-5 grid gap-3.5 sm:grid-cols-2 lg:grid-cols-4">
        <Card size="sm">
          <CardHeader>
            <CardDescription>
              {account.type === 'credit_card' ? 'Balance (debt)' : 'Balance'}
            </CardDescription>
            <CardTitle className="text-xl tabular-nums">
              <Amount minor={account.balance} currency={account.currency} />
            </CardTitle>
          </CardHeader>
        </Card>
        {account.type === 'credit_card' && (card || account.creditLimit != null) ? (
          <Card size="sm">
            <CardHeader>
              <CardDescription>{card ? 'Available limit' : 'Credit limit'}</CardDescription>
              <CardTitle className="text-xl tabular-nums">
                {card
                  ? card.availableLimit == null
                    ? '—'
                    : formatMoney(card.availableLimit, account.currency)
                  : formatMoney(account.creditLimit ?? 0, account.currency)}
              </CardTitle>
              {card ? (
                <p className="text-xs text-muted-foreground">
                  of {card.limit == null ? '—' : formatMoney(card.limit, account.currency)}
                </p>
              ) : null}
            </CardHeader>
          </Card>
        ) : null}
        {account.accountNumber ? (
          <Card size="sm">
            <CardHeader>
              <CardDescription>Account number</CardDescription>
              <CardTitle className="text-base">{account.accountNumber}</CardTitle>
            </CardHeader>
          </Card>
        ) : null}
        <Card size="sm">
          <CardHeader>
            <CardDescription>Status</CardDescription>
            <CardTitle className="text-base">
              <Badge
                variant="outline"
                className={
                  account.status === 'active'
                    ? 'border-transparent bg-emerald-50 text-emerald-700 dark:bg-emerald-500/15 dark:text-emerald-400'
                    : 'border-transparent bg-secondary text-secondary-foreground'
                }
              >
                {account.status}
              </Badge>
            </CardTitle>
          </CardHeader>
        </Card>
      </div>

      {account.type === 'credit_card' ? (
        <section className="mt-6">
          <h2 className="mb-2.5 text-[15px] font-semibold tracking-tight">Credit card</h2>
          <Card>
            <CardHeader>
              <CardDescription>
                {card
                  ? 'Read-only fields synced from the connected provider.'
                  : 'No provider data yet. The limit and statement closing day are managed manually.'}
              </CardDescription>
            </CardHeader>
            <CardContent>
              <dl className="grid gap-x-6 gap-y-2 text-sm sm:grid-cols-2">
                <div className="flex justify-between gap-3 border-b py-1.5">
                  <dt className="text-muted-foreground">Statement closing day</dt>
                  <dd>
                    {account.statementCloseDay != null ? `Day ${account.statementCloseDay}` : '—'}
                  </dd>
                </div>
                {card ? (
                  <>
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
                  </>
                ) : null}
              </dl>
            </CardContent>
          </Card>
        </section>
      ) : null}

      <AccountTransactionsSection
        account={account}
        scopeQuery={scopeQuery}
        canManageSpace={canManageSpace}
      />
    </div>
  )
}

interface AccountTransactionsSectionProps {
  account: Account
  scopeQuery: OwnerScopeQuery
  canManageSpace: boolean
}

function AccountTransactionsSection({
  account,
  scopeQuery,
  canManageSpace,
}: AccountTransactionsSectionProps) {
  const isCreditCard = account.type === 'credit_card'
  const closeDay = isCreditCard ? account.statementCloseDay : null
  const useStatement = closeDay != null
  const periodParam = useStatement ? 'statement' : 'month'

  const defaultPeriodKey = useMemo(
    () => (closeDay != null ? currentStatementKey(closeDay) : currentMonthKey()),
    [closeDay],
  )

  const {
    periodKey,
    setPeriodKey,
    filters,
    setFilters,
    clearAllFilters,
    hasActiveFilters,
    toQuery,
  } = useTxFilters({
    periodParam,
    defaultPeriodKey,
  })

  const period = useMemo(
    () => (closeDay != null ? statementPeriod(periodKey, closeDay) : monthPeriod(periodKey)),
    [closeDay, periodKey],
  )

  const [transactions, setTransactions] = useState<Transaction[]>([])
  const [categories, setCategories] = useState<Category[]>([])
  const [tags, setTags] = useState<string[]>([])
  const [txError, setTxError] = useState<string | null>(null)

  useEffect(() => {
    Promise.all([
      api.categories.list({ ...scopeQuery, limit: 200 }),
      api.transactions.tags(scopeQuery),
    ])
      .then(([catPage, tagResp]) => {
        setCategories(catPage.data)
        setTags(tagResp.data)
      })
      .catch(() => {
        setCategories([])
        setTags([])
      })
  }, [scopeQuery])

  useEffect(() => {
    api.transactions
      .list(
        toQuery(period, {
          ...scopeQuery,
          accountId: account.id,
          limit: 200,
        }),
      )
      .then((page) => {
        setTxError(null)
        setTransactions(page.data)
      })
      .catch((error: unknown) => setTxError(messageOf(error)))
  }, [account.id, period, scopeQuery, toQuery])

  const categoryName = (categoryId: string | null) =>
    categoryId ? (categories.find((category) => category.id === categoryId)?.name ?? '—') : '—'

  const statementHint =
    isCreditCard && closeDay == null ? (
      <span>
        Showing calendar months.{' '}
        {canManageSpace ? (
          <Link to={`/accounts/${account.id}/edit`} className="text-primary underline">
            Set a statement closing day
          </Link>
        ) : (
          'Set a statement closing day'
        )}{' '}
        to browse by statement period.
      </span>
    ) : null

  return (
    <section className="mt-6">
      <h2
        id="account-transactions-heading"
        className="mb-2.5 text-[15px] font-semibold tracking-tight"
      >
        Transactions
      </h2>

      <TransactionFilterBar
        period={period}
        currentPeriodKey={defaultPeriodKey}
        unitLabel={useStatement ? 'statement' : 'month'}
        onPeriodChange={setPeriodKey}
        leftSlot={
          <Button asChild size="lg" className="rounded-full px-4">
            <Link to="/transactions/new">
              <Plus className="size-4" />
              New transaction
            </Link>
          </Button>
        }
        hint={statementHint}
        showOrigin={false}
        categories={categories}
        tags={tags}
        value={filters}
        hasActiveFilters={hasActiveFilters}
        onChange={setFilters}
        onClearAll={clearAllFilters}
      />

      {txError ? (
        <p className="text-sm text-destructive">{txError}</p>
      ) : (
        <div
          tabIndex={0}
          role="region"
          aria-labelledby="account-transactions-heading"
          className="overflow-x-auto rounded-[10px] border border-border bg-card shadow-sm"
        >
          <table className="w-full min-w-[640px] text-sm">
            <thead className="bg-muted text-left text-[11px] tracking-[0.04em] text-muted-foreground uppercase">
              <tr>
                <th className="px-3 py-2.5 font-semibold">Date</th>
                <th className="px-3 py-2.5 font-semibold">Description</th>
                <th className="px-3 py-2.5 font-semibold">Category</th>
                <th className="px-3 py-2.5 font-semibold">Type</th>
                <th className="px-3 py-2.5 text-right font-semibold">Amount</th>
                <th className="px-3 py-2.5 font-semibold">Status</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-border">
              {transactions.length === 0 ? (
                <tr>
                  <td colSpan={6} className="px-3 py-6 text-center text-sm text-muted-foreground">
                    No transactions in {period.label}.
                  </td>
                </tr>
              ) : (
                transactions.map((transaction) => (
                  <tr key={transaction.id} className="align-middle hover:bg-muted/60">
                    <td className="px-3 py-2.5 whitespace-nowrap">{transaction.date}</td>
                    <td className="px-3 py-2.5">
                      <span>{transaction.description || '—'}</span>
                      <InstallmentBadge installment={transaction.installment} />
                      {transaction.source === 'synced' ? (
                        <Badge variant="secondary" className="ml-1.5 text-[11px]">
                          synced
                        </Badge>
                      ) : null}
                    </td>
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
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      )}
    </section>
  )
}
