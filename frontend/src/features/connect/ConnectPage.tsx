import { useCallback, useEffect, useState, type FormEvent } from 'react'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { api, type Connection, type ConnectToken } from '@/lib/api'

import { useSpace } from '@/features/households/SpaceContext'

type LoadState =
  { phase: 'loading' } | { phase: 'ok'; data: Connection[] } | { phase: 'error'; message: string }

function messageOf(error: unknown): string {
  return error instanceof Error ? error.message : 'unknown error'
}

function statusBadgeClass(status: Connection['status']): string {
  switch (status) {
    case 'connected':
      return 'border-transparent bg-[#dcfce7] text-[#15803d]'
    case 'syncing':
      return 'border-transparent bg-amber-50 text-amber-700 dark:bg-amber-500/15 dark:text-amber-400'
    case 'error':
      return 'border-transparent bg-[#fee2e2] text-[#b91c1c]'
    case 'disconnected':
      return 'border-transparent bg-muted text-muted-foreground'
  }
}

export function ConnectPage() {
  const { activeSpace, canManageSpace, ownerLabel } = useSpace()
  const [state, setState] = useState<LoadState>({ phase: 'loading' })
  const [busyId, setBusyId] = useState<string | null>(null)
  const [confirmDisconnectId, setConfirmDisconnectId] = useState<string | null>(null)
  const [connecting, setConnecting] = useState(false)
  const [connectToken, setConnectToken] = useState<ConnectToken | null>(null)
  const [manualItemId, setManualItemId] = useState('')
  const [manualInstitution, setManualInstitution] = useState('')
  const [feedback, setFeedback] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)

  const load = useCallback(() => {
    api.connections
      .list({ limit: 100 })
      .then((page) => setState({ phase: 'ok', data: page.data }))
      .catch((err: unknown) => setState({ phase: 'error', message: messageOf(err) }))
  }, [])

  useEffect(() => {
    load()
  }, [load])

  const ownerPayload =
    activeSpace.ownerType === 'household'
      ? { ownerType: 'household' as const, ownerHouseholdId: activeSpace.ownerId }
      : { ownerType: 'user' as const }

  async function handleQuickConnect(institutionName: string, slug: string) {
    setConnecting(true)
    setError(null)
    setFeedback(null)
    try {
      const token = await api.connections.createConnectToken()
      setConnectToken(token)
      if (token.widgetUrl) {
        window.open(token.widgetUrl, '_blank', 'noopener,noreferrer')
        setManualInstitution(institutionName)
        setFeedback(
          `Opened ${token.provider} Connect widget. After authorizing ${institutionName}, paste the returned item ID below to link it to ${activeSpace.label}.`,
        )
        return
      }
      // Mock provider: immediately register and sync a deterministic item.
      const itemId = `${slug}-${Date.now()}`
      await api.connections.create({
        externalItemId: itemId,
        institutionName,
        ...ownerPayload,
      })
      setFeedback(`Connected ${institutionName} in ${activeSpace.label} and synced accounts.`)
      load()
    } catch (err) {
      setError(messageOf(err))
    } finally {
      setConnecting(false)
    }
  }

  async function handleLinkItem(event: FormEvent) {
    event.preventDefault()
    const itemId = manualItemId.trim()
    if (!itemId) return
    setConnecting(true)
    setError(null)
    setFeedback(null)
    try {
      await api.connections.create({
        externalItemId: itemId,
        institutionName: manualInstitution.trim() || undefined,
        ...ownerPayload,
      })
      setManualItemId('')
      setManualInstitution('')
      setConnectToken(null)
      setFeedback(`Linked item ${itemId} to ${activeSpace.label}.`)
      load()
    } catch (err) {
      setError(messageOf(err))
    } finally {
      setConnecting(false)
    }
  }

  async function handleSync(id: string) {
    setBusyId(id)
    setError(null)
    setFeedback(null)
    try {
      const result = await api.connections.sync(id)
      setFeedback(
        `Synced ${result.synced.accounts} account(s), ${result.synced.transactions} transaction(s), ${result.synced.investments} investment(s).`,
      )
      load()
    } catch (err) {
      setError(messageOf(err))
    } finally {
      setBusyId(null)
    }
  }

  async function handleDisconnect(id: string) {
    setBusyId(id)
    setError(null)
    setFeedback(null)
    try {
      await api.connections.disconnect(id)
      setConfirmDisconnectId(null)
      setFeedback('Connection disconnected. Imported accounts and transactions were kept.')
      load()
    } catch (err) {
      setError(messageOf(err))
    } finally {
      setBusyId(null)
    }
  }

  return (
    <div>
      <header className="mb-[18px]">
        <h1 className="text-[22px] font-semibold tracking-tight">Connect</h1>
        <p className="mt-1 text-sm text-muted-foreground">
          Link bank &amp; credit-card accounts (read-only). New connections land in{' '}
          <span>
            <Badge className="align-middle border-transparent bg-[#eef2ff] text-[#4f46e5]">
              {activeSpace.label}
            </Badge>
            .
          </span>
        </p>
      </header>

      {!canManageSpace ? (
        <p className="mb-4 rounded-lg border border-border bg-card px-3.5 py-2.5 text-sm text-muted-foreground">
          Only household owners and admins can add new connections to {activeSpace.label}.
        </p>
      ) : null}

      {feedback ? (
        <p className="mb-4 rounded-lg border border-[#bbf7d0] bg-[#f0fdf4] px-3.5 py-2.5 text-sm text-[#166534]">
          {feedback}
        </p>
      ) : null}

      {error ? (
        <p className="mb-4 rounded-lg border border-destructive/30 bg-destructive/10 px-3.5 py-2.5 text-sm text-destructive">
          {error}
        </p>
      ) : null}

      <div className="mb-6 grid gap-3.5 sm:grid-cols-2 lg:grid-cols-3">
        <Card size="sm">
          <CardHeader>
            <CardTitle className="text-base">Nubank</CardTitle>
            <CardDescription>Checking &amp; credit card</CardDescription>
          </CardHeader>
          <CardContent>
            <Button
              disabled={!canManageSpace || connecting}
              onClick={() => void handleQuickConnect('Nubank', 'item-nubank')}
            >
              {connecting ? 'Connecting…' : 'Connect Nubank'}
            </Button>
          </CardContent>
        </Card>

        <Card size="sm">
          <CardHeader>
            <CardTitle className="text-base">Banco Inter</CardTitle>
            <CardDescription>Checking</CardDescription>
          </CardHeader>
          <CardContent>
            <Button
              disabled={!canManageSpace || connecting}
              onClick={() => void handleQuickConnect('Banco Inter', 'item-inter')}
            >
              {connecting ? 'Connecting…' : 'Connect Banco Inter'}
            </Button>
          </CardContent>
        </Card>
      </div>

      {connectToken?.widgetUrl ? (
        <Card className="mb-6">
          <CardHeader>
            <CardTitle className="text-base">Finish {connectToken.provider} connection</CardTitle>
            <CardDescription>
              Complete authorization in the provider widget, then paste the returned Item ID to
              import accounts into {activeSpace.label}.
            </CardDescription>
          </CardHeader>
          <CardContent>
            <form onSubmit={(e) => void handleLinkItem(e)} className="grid gap-3 sm:grid-cols-3">
              <div className="space-y-1.5">
                <Label htmlFor="external-item-id">Item ID</Label>
                <Input
                  id="external-item-id"
                  value={manualItemId}
                  onChange={(e) => setManualItemId(e.target.value)}
                  placeholder="e.g. item-uuid"
                  required
                />
              </div>
              <div className="space-y-1.5">
                <Label htmlFor="institution-name">Institution (optional)</Label>
                <Input
                  id="institution-name"
                  value={manualInstitution}
                  onChange={(e) => setManualInstitution(e.target.value)}
                  placeholder="Nubank"
                />
              </div>
              <div className="flex items-end">
                <Button type="submit" disabled={connecting || !manualItemId.trim()}>
                  {connecting ? 'Linking…' : 'Link & Sync'}
                </Button>
              </div>
            </form>
          </CardContent>
        </Card>
      ) : null}

      <section className="mt-6">
        <h2
          id="connected-institutions-heading"
          className="mb-2.5 text-[15px] font-semibold tracking-tight"
        >
          Connected institutions
        </h2>
        {state.phase === 'loading' ? (
          <p className="text-sm text-muted-foreground">Loading connections…</p>
        ) : state.phase === 'error' ? (
          <p className="text-sm text-destructive">{state.message}</p>
        ) : (
          <div
            tabIndex={0}
            role="region"
            aria-labelledby="connected-institutions-heading"
            className="overflow-x-auto rounded-[10px] border border-border bg-card shadow-sm"
          >
            <table className="w-full min-w-[480px] text-sm">
              <thead className="bg-muted text-left text-[11px] tracking-[0.04em] text-muted-foreground uppercase">
                <tr>
                  <th className="px-3 py-2.5 font-semibold">Institution</th>
                  <th className="px-3 py-2.5 font-semibold">Owner</th>
                  <th className="px-3 py-2.5 font-semibold">Status</th>
                  <th className="px-3 py-2.5 font-semibold">Last synced</th>
                  <th className="px-3 py-2.5 text-right font-semibold" />
                </tr>
              </thead>
              <tbody className="divide-y divide-border">
                {state.data.length === 0 ? (
                  <tr>
                    <td colSpan={5} className="px-3 py-6 text-center text-sm text-muted-foreground">
                      No connections yet.
                    </td>
                  </tr>
                ) : (
                  state.data.map((conn) => {
                    const disconnected = conn.status === 'disconnected'
                    const isBusy = busyId === conn.id
                    return (
                      <tr key={conn.id} className="align-middle hover:bg-muted/60">
                        <td className="px-3 py-2.5 font-medium">
                          {conn.institutionName || conn.externalItemId}
                        </td>
                        <td className="px-3 py-2.5">
                          <Badge className="border-transparent bg-[#eef2ff] text-[#4f46e5]">
                            {ownerLabel(conn.ownerType, conn.ownerHouseholdId)}
                          </Badge>
                        </td>
                        <td className="px-3 py-2.5">
                          <Badge className={statusBadgeClass(conn.status)}>{conn.status}</Badge>
                        </td>
                        <td className="px-3 py-2.5 text-muted-foreground">
                          {conn.lastSyncedAt ? new Date(conn.lastSyncedAt).toLocaleString() : '—'}
                        </td>
                        <td className="px-3 py-2.5 text-right whitespace-nowrap">
                          {disconnected ? (
                            <span className="text-xs text-muted-foreground">
                              Disconnected{' '}
                              {conn.disconnectedAt
                                ? new Date(conn.disconnectedAt).toLocaleDateString()
                                : ''}
                            </span>
                          ) : confirmDisconnectId === conn.id ? (
                            <div className="inline-flex items-center gap-1.5">
                              <span className="text-xs text-muted-foreground">Disconnect?</span>
                              <Button
                                size="sm"
                                variant="ghost"
                                disabled={isBusy}
                                onClick={() => setConfirmDisconnectId(null)}
                              >
                                Cancel
                              </Button>
                              <Button
                                size="sm"
                                variant="destructive"
                                disabled={isBusy}
                                onClick={() => void handleDisconnect(conn.id)}
                              >
                                {isBusy ? 'Disconnecting…' : 'Disconnect'}
                              </Button>
                            </div>
                          ) : (
                            <div className="inline-flex items-center gap-1.5">
                              <Button
                                size="sm"
                                variant="outline"
                                disabled={isBusy}
                                onClick={() => void handleSync(conn.id)}
                              >
                                {isBusy ? 'Syncing…' : 'Sync now'}
                              </Button>
                              <Button
                                size="sm"
                                variant="ghost"
                                className="text-destructive hover:bg-destructive/10 hover:text-destructive"
                                disabled={isBusy}
                                onClick={() => setConfirmDisconnectId(conn.id)}
                              >
                                Disconnect
                              </Button>
                            </div>
                          )}
                        </td>
                      </tr>
                    )
                  })
                )}
              </tbody>
            </table>
          </div>
        )}
      </section>
    </div>
  )
}
