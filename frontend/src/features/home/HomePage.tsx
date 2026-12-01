import { useCallback, useEffect, useState } from 'react'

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

import { useAuth } from '@/features/auth/AuthContext'

type Phase<T> =
  { phase: 'loading' } | { phase: 'ok'; data: T } | { phase: 'error'; message: string }

function messageOf(error: unknown): string {
  return error instanceof Error ? error.message : 'unknown error'
}

export function HomePage() {
  const { session, signOut } = useAuth()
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

  const email = me.phase === 'ok' ? me.data.email : (session?.user.email ?? '')
  const displayName =
    me.phase === 'ok' && me.data.displayName ? me.data.displayName : (email.split('@')[0] ?? '')

  return (
    <div className="min-h-svh bg-background text-foreground">
      <header className="flex items-center justify-between border-b px-6 py-4">
        <div>
          <h1 className="text-lg font-semibold">Fintrack</h1>
          <p className="text-sm text-muted-foreground">{displayName || 'Signed in'}</p>
        </div>
        <div className="flex items-center gap-3">
          <span className="hidden text-sm text-muted-foreground sm:inline">{email}</span>
          <Button variant="outline" size="sm" onClick={() => void signOut()}>
            Sign out
          </Button>
        </div>
      </header>

      <main className="mx-auto w-full max-w-lg space-y-4 p-6">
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
      </main>
    </div>
  )
}
