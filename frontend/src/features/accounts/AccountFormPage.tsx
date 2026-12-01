import { useEffect, useState, type FormEvent } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'

import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { api, type AccountInput, type AccountType, type OwnerType } from '@/lib/api'
import { accountTypeLabel, minorToInput, parseMoneyToMinor } from '@/lib/money'

import { useSpace } from '@/features/households/SpaceContext'

const ACCOUNT_TYPES: AccountType[] = [
  'checking',
  'savings',
  'credit_card',
  'cash',
  'investment',
  'other',
]

interface FormState {
  name: string
  type: AccountType
  currency: string
  institution: string
  accountNumber: string
  balance: string
  creditLimit: string
  statementCloseDay: string
  ownerKey: string
}

const EMPTY_FORM: FormState = {
  name: '',
  type: 'checking',
  currency: 'BRL',
  institution: '',
  accountNumber: '',
  balance: '',
  creditLimit: '',
  statementCloseDay: '',
  ownerKey: 'user',
}

function messageOf(error: unknown): string {
  return error instanceof Error ? error.message : 'unknown error'
}

function ownerKeyFrom(ownerType: OwnerType, ownerHouseholdId: string | null): string {
  return ownerType === 'household' && ownerHouseholdId ? `household:${ownerHouseholdId}` : 'user'
}

export function AccountFormPage() {
  const { id } = useParams()
  const editing = Boolean(id)
  const navigate = useNavigate()
  const { me, activeSpace, canManageSpace, manageableHouseholds, selectSpace } = useSpace()

  const defaultOwnerKey =
    activeSpace.ownerType === 'household' && canManageSpace
      ? `household:${activeSpace.ownerId}`
      : 'user'

  const [form, setForm] = useState<FormState>(() => ({
    ...EMPTY_FORM,
    ownerKey: editing ? 'user' : defaultOwnerKey,
  }))
  const [ownerTouched, setOwnerTouched] = useState(false)
  const [providerCloseDate, setProviderCloseDate] = useState<string | null>(null)
  const [loading, setLoading] = useState(editing)
  const [loadError, setLoadError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    if (!id) return
    api.accounts
      .get(id)
      .then((account) => {
        setForm({
          name: account.name,
          type: account.type,
          currency: account.currency,
          institution: account.institution ?? '',
          accountNumber: account.accountNumber ?? '',
          balance: minorToInput(account.balance),
          creditLimit: minorToInput(account.creditLimit),
          statementCloseDay:
            account.statementCloseDay != null ? String(account.statementCloseDay) : '',
          ownerKey: ownerKeyFrom(account.ownerType, account.ownerHouseholdId),
        })
        setProviderCloseDate(account.creditCard?.closeDate ?? null)
        setLoading(false)
      })
      .catch((err: unknown) => {
        setLoadError(messageOf(err))
        setLoading(false)
      })
  }, [id])

  const effectiveOwnerKey = !editing && !ownerTouched ? defaultOwnerKey : form.ownerKey

  function update<K extends keyof FormState>(key: K, value: FormState[K]) {
    if (key === 'ownerKey') setOwnerTouched(true)
    setForm((previous) => ({ ...previous, [key]: value }))
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setError(null)

    const name = form.name.trim()
    if (!name) {
      setError('Name is required.')
      return
    }

    const currency = form.currency.trim().toUpperCase()
    if (!/^[A-Z]{3}$/.test(currency)) {
      setError('Currency must be a 3-letter ISO code, e.g. BRL or USD.')
      return
    }

    const balance = form.balance.trim() ? parseMoneyToMinor(form.balance) : 0
    if (balance === null) {
      setError('Balance must be a number with up to 2 decimal places.')
      return
    }

    let creditLimit: number | null = null
    let statementCloseDay: number | null = null
    if (form.type === 'credit_card') {
      creditLimit = form.creditLimit.trim() ? parseMoneyToMinor(form.creditLimit) : null
      if (form.creditLimit.trim() && creditLimit === null) {
        setError('Credit limit must be a number with up to 2 decimal places.')
        return
      }
      if (creditLimit !== null && creditLimit < 0) {
        setError('Credit limit must not be negative.')
        return
      }
      if (form.statementCloseDay.trim()) {
        const parsed = Number(form.statementCloseDay.trim())
        if (!Number.isInteger(parsed) || parsed < 1 || parsed > 31) {
          setError('Statement closing day must be a whole number between 1 and 31.')
          return
        }
        statementCloseDay = parsed
      }
    }

    const isHousehold = effectiveOwnerKey.startsWith('household:')
    const targetHouseholdId = isHousehold ? effectiveOwnerKey.slice('household:'.length) : null

    const input: AccountInput = {
      name,
      type: form.type,
      currency,
      institution: form.institution.trim() || null,
      accountNumber: form.accountNumber.trim() || null,
      balance,
      creditLimit,
      statementCloseDay,
      ownerType: isHousehold ? 'household' : 'user',
      ownerUserId: isHousehold ? null : (me?.id ?? null),
      ownerHouseholdId: targetHouseholdId,
    }

    setSubmitting(true)
    try {
      const account =
        editing && id ? await api.accounts.update(id, input) : await api.accounts.create(input)
      if (account.ownerType === 'household' && account.ownerHouseholdId) {
        selectSpace('household', account.ownerHouseholdId)
      } else if (me) {
        selectSpace('user', me.id)
      }
      navigate(`/accounts/${account.id}`)
    } catch (err) {
      setError(messageOf(err))
      setSubmitting(false)
    }
  }

  if (loading) {
    return <p className="text-sm text-muted-foreground">Loading account…</p>
  }

  if (loadError) {
    return (
      <div className="space-y-4">
        <p className="text-sm text-destructive">{loadError}</p>
        <Button asChild variant="outline">
          <Link to="/accounts">Back to accounts</Link>
        </Button>
      </div>
    )
  }

  const ownerOptions = [
    { key: 'user', label: 'Personal' },
    ...manageableHouseholds.map((household) => ({
      key: `household:${household.id}`,
      label: `Shared · ${household.name}`,
    })),
  ]
  const currentOwnerMissing = !ownerOptions.some((option) => option.key === effectiveOwnerKey)

  return (
    <div>
      <header className="mb-[18px]">
        <Link to="/accounts" className="text-sm text-muted-foreground hover:underline">
          ← Accounts
        </Link>
        <h1 className="mt-1 text-[22px] font-semibold tracking-tight">
          {editing ? 'Edit account' : 'New account'}
        </h1>
        <p className="mt-1 text-sm text-muted-foreground">
          Amounts are entered in the account currency; the API stores integer minor units.
        </p>
      </header>

      <Card>
        <CardHeader>
          <CardTitle>Account details</CardTitle>
          <CardDescription>
            Choose Personal or share this account with a household you own or administer.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <form className="space-y-4" onSubmit={(event) => void handleSubmit(event)}>
            <div className="grid gap-4 sm:grid-cols-2">
              <div className="space-y-1.5">
                <Label htmlFor="name">Name</Label>
                <Input
                  id="name"
                  name="name"
                  required
                  value={form.name}
                  onChange={(event) => update('name', event.target.value)}
                  disabled={submitting}
                  placeholder="Checking"
                />
              </div>
              <div className="space-y-1.5">
                <Label htmlFor="type">Type</Label>
                <select
                  id="type"
                  name="type"
                  className="h-8 w-full rounded-lg border border-input bg-transparent px-2.5 text-base outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 disabled:opacity-50 md:text-sm dark:bg-input/30"
                  value={form.type}
                  onChange={(event) => update('type', event.target.value as AccountType)}
                  disabled={submitting}
                >
                  {ACCOUNT_TYPES.map((type) => (
                    <option key={type} value={type}>
                      {accountTypeLabel(type)}
                    </option>
                  ))}
                </select>
              </div>
              <div className="space-y-1.5">
                <Label htmlFor="currency">Currency</Label>
                <Input
                  id="currency"
                  name="currency"
                  value={form.currency}
                  onChange={(event) => update('currency', event.target.value.toUpperCase())}
                  maxLength={3}
                  disabled={submitting}
                  placeholder="BRL"
                />
              </div>
              <div className="space-y-1.5">
                <Label htmlFor="institution">Institution</Label>
                <Input
                  id="institution"
                  name="institution"
                  value={form.institution}
                  onChange={(event) => update('institution', event.target.value)}
                  disabled={submitting}
                  placeholder="Nubank"
                />
              </div>
              <div className="space-y-1.5">
                <Label htmlFor="accountNumber">Account number</Label>
                <Input
                  id="accountNumber"
                  name="accountNumber"
                  value={form.accountNumber}
                  onChange={(event) => update('accountNumber', event.target.value)}
                  disabled={submitting}
                  placeholder="•••• 1234"
                />
              </div>
              <div className="space-y-1.5">
                <Label htmlFor="balance">
                  {form.type === 'credit_card' ? 'Balance (debt is negative)' : 'Balance'}
                </Label>
                <Input
                  id="balance"
                  name="balance"
                  inputMode="decimal"
                  value={form.balance}
                  onChange={(event) => update('balance', event.target.value)}
                  disabled={submitting}
                  placeholder="0.00"
                />
              </div>
              {form.type === 'credit_card' ? (
                <>
                  <div className="space-y-1.5">
                    <Label htmlFor="creditLimit">Credit limit</Label>
                    <Input
                      id="creditLimit"
                      name="creditLimit"
                      inputMode="decimal"
                      value={form.creditLimit}
                      onChange={(event) => update('creditLimit', event.target.value)}
                      disabled={submitting}
                      placeholder="5000.00"
                    />
                  </div>
                  <div className="space-y-1.5">
                    <Label htmlFor="statementCloseDay">Statement closing day</Label>
                    <Input
                      id="statementCloseDay"
                      name="statementCloseDay"
                      type="number"
                      min={1}
                      max={31}
                      inputMode="numeric"
                      value={form.statementCloseDay}
                      onChange={(event) => update('statementCloseDay', event.target.value)}
                      disabled={submitting}
                      placeholder="1–31"
                    />
                    {providerCloseDate ? (
                      <p className="text-xs text-muted-foreground">
                        Pre-filled from provider closing date ({providerCloseDate}). You can
                        override it here.
                      </p>
                    ) : (
                      <p className="text-xs text-muted-foreground">
                        Day of the month the statement closes (1–31). Used to group transactions by
                        statement period.
                      </p>
                    )}
                  </div>
                </>
              ) : null}
              <div className="space-y-1.5">
                <Label htmlFor="owner">Owner</Label>
                <select
                  id="owner"
                  name="owner"
                  className="h-8 w-full rounded-lg border border-input bg-transparent px-2.5 text-base outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 disabled:opacity-50 md:text-sm dark:bg-input/30"
                  value={effectiveOwnerKey}
                  onChange={(event) => update('ownerKey', event.target.value)}
                  disabled={submitting}
                >
                  {ownerOptions.map((option) => (
                    <option key={option.key} value={option.key}>
                      {option.label}
                    </option>
                  ))}
                  {currentOwnerMissing ? (
                    <option value={effectiveOwnerKey}>Shared household</option>
                  ) : null}
                </select>
                <p className="text-xs text-muted-foreground">
                  {manageableHouseholds.length === 0
                    ? 'Create a household on the Households page to share accounts.'
                    : 'Shared accounts are visible to all members of the selected household.'}
                </p>
              </div>
            </div>

            {error ? (
              <p className="text-sm text-destructive" role="alert">
                {error}
              </p>
            ) : null}

            <div className="flex items-center justify-end gap-2">
              <Button asChild variant="ghost">
                <Link to={editing && id ? `/accounts/${id}` : '/accounts'}>Cancel</Link>
              </Button>
              <Button type="submit" disabled={submitting}>
                {submitting ? 'Saving…' : editing ? 'Save changes' : 'Create account'}
              </Button>
            </div>
          </form>
        </CardContent>
      </Card>
    </div>
  )
}
