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
import { api, type HealthResponse } from '@/lib/api'

type CheckState =
  | { phase: 'checking' }
  | { phase: 'ok'; health: HealthResponse }
  | { phase: 'error'; message: string }

function messageOf(error: unknown): string {
  return error instanceof Error ? error.message : 'unknown error'
}

export default function App() {
  const [state, setState] = useState<CheckState>({ phase: 'checking' })

  // Fetch on mount. State settles in the promise callbacks, never synchronously
  // in the effect body (react-hooks/set-state-in-effect).
  useEffect(() => {
    let cancelled = false

    api
      .health()
      .then((health) => {
        if (!cancelled) setState({ phase: 'ok', health })
      })
      .catch((error: unknown) => {
        if (!cancelled) setState({ phase: 'error', message: messageOf(error) })
      })

    return () => {
      cancelled = true
    }
  }, [])

  const retry = useCallback(() => {
    setState({ phase: 'checking' })
    api
      .health()
      .then((health) => setState({ phase: 'ok', health }))
      .catch((error: unknown) => setState({ phase: 'error', message: messageOf(error) }))
  }, [])

  return (
    <div className="min-h-svh bg-background text-foreground">
      <header className="border-b px-6 py-4">
        <h1 className="text-lg font-semibold">Fintrack</h1>
        <p className="text-sm text-muted-foreground">Scaffold — Part 00</p>
      </header>

      <main className="mx-auto w-full max-w-lg p-6">
        <Card>
          <CardHeader>
            <CardTitle>API health</CardTitle>
            <CardDescription>
              Calls <code className="text-xs">/api/health</code> through the Vite proxy.
            </CardDescription>
            <CardAction>
              <Badge variant={state.phase === 'ok' ? 'secondary' : 'destructive'}>
                {state.phase === 'ok' ? 'online' : state.phase}
              </Badge>
            </CardAction>
          </CardHeader>
          <CardContent className="space-y-3">
            {state.phase === 'ok' ? (
              <dl className="grid grid-cols-2 gap-y-1 text-sm">
                <dt className="text-muted-foreground">service</dt>
                <dd className="text-right font-mono">{state.health.service}</dd>
                <dt className="text-muted-foreground">status</dt>
                <dd className="text-right font-mono">{state.health.status}</dd>
                <dt className="text-muted-foreground">uptime</dt>
                <dd className="text-right font-mono">{state.health.uptime}</dd>
              </dl>
            ) : state.phase === 'error' ? (
              <p className="text-sm text-destructive">{state.message}</p>
            ) : (
              <p className="text-sm text-muted-foreground">checking…</p>
            )}

            <Separator />

            <Button onClick={retry} disabled={state.phase === 'checking'}>
              Retry
            </Button>
          </CardContent>
        </Card>
      </main>
    </div>
  )
}
