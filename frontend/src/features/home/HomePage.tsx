import { useCallback, useEffect, useState } from 'react'
import { Link } from 'react-router-dom'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Card,
  CardAction,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'
import { Separator } from '@/components/ui/separator'
import { api, type HealthResponse, type User } from '@/lib/api'

type Phase<T> =
  { phase: 'loading' } | { phase: 'ok'; data: T } | { phase: 'error'; message: string }

function messageOf(error: unknown): string {
  return error instanceof Error ? error.message : 'unknown error'
}

export function HomePage() {
  const [health, setHealth] = useState<Phase<HealthResponse>>({ phase: 'loading' })
  const [me, setMe] = useState<Phase<User>>({ phase: 'loading' })

  const load = useCallback(() => {
    api
      .health()
      .then((data) => setHealth({ phase: 'ok', data }))
      .catch((error: unknown) => setHealth({ phase: 'error', message: messageOf(error) }))

    api
      .me()
      .then((data) => setMe({ phase: 'ok', data }))
      .catch((error: unknown) => setMe({ phase: 'error', message: messageOf(error) }))
  }, [])

  // Settle state in promise callbacks, never synchronously in the effect body
  // (react-hooks/set-state-in-effect).
  useEffect(() => {
    load()
  }, [load])

  return (
    <div>
      <header className="mb-[18px]">
        <h1 className="text-[22px] font-semibold tracking-tight">Dashboard</h1>
        <p className="mt-1 text-sm text-muted-foreground">
          Your personal space. Accounts and credit cards are available now; transactions,
          investments and reconciliation arrive in later parts.
        </p>
      </header>

      <div className="mb-4 flex flex-wrap gap-2">
        <Button asChild size="lg">
          <Link to="/accounts/new">Add account</Link>
        </Button>
        <Button asChild size="lg" variant="outline">
          <Link to="/accounts">View accounts</Link>
        </Button>
      </div>

      <div className="grid gap-4 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle>Current user</CardTitle>
            <CardDescription>
              Loaded from <code className="text-xs">GET /api/v1/me</code> with the Supabase token.
            </CardDescription>
            <CardAction>
              <Badge variant={me.phase === 'ok' ? 'secondary' : 'destructive'}>
                {me.phase === 'ok' ? 'authenticated' : me.phase}
              </Badge>
            </CardAction>
          </CardHeader>
          <CardContent>
            {me.phase === 'ok' ? (
              <dl className="grid grid-cols-[auto_1fr] gap-x-3 gap-y-1 text-sm">
                <dt className="text-muted-foreground">id</dt>
                <dd className="truncate text-right font-mono">{me.data.id}</dd>
                <dt className="text-muted-foreground">email</dt>
                <dd className="truncate text-right">{me.data.email}</dd>
                <dt className="text-muted-foreground">display name</dt>
                <dd className="truncate text-right">{me.data.displayName}</dd>
              </dl>
            ) : me.phase === 'error' ? (
              <p className="text-sm text-destructive">{me.message}</p>
            ) : (
              <p className="text-sm text-muted-foreground">checking…</p>
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>API health</CardTitle>
            <CardDescription>
              Calls <code className="text-xs">/api/health</code> through the Vite proxy.
            </CardDescription>
            <CardAction>
              <Badge variant={health.phase === 'ok' ? 'secondary' : 'destructive'}>
                {health.phase === 'ok' ? 'online' : health.phase}
              </Badge>
            </CardAction>
          </CardHeader>
          <CardContent className="space-y-3">
            {health.phase === 'ok' ? (
              <dl className="grid grid-cols-2 gap-y-1 text-sm">
                <dt className="text-muted-foreground">service</dt>
                <dd className="text-right font-mono">{health.data.service}</dd>
                <dt className="text-muted-foreground">status</dt>
                <dd className="text-right font-mono">{health.data.status}</dd>
                <dt className="text-muted-foreground">uptime</dt>
                <dd className="text-right font-mono">{health.data.uptime}</dd>
              </dl>
            ) : health.phase === 'error' ? (
              <p className="text-sm text-destructive">{health.message}</p>
            ) : (
              <p className="text-sm text-muted-foreground">checking…</p>
            )}

            <Separator />

            <Button
              variant="outline"
              onClick={load}
              disabled={health.phase === 'loading' && me.phase === 'loading'}
            >
              Refresh
            </Button>
          </CardContent>
        </Card>
      </div>
    </div>
  )
}
