import { useCallback, useEffect, useState, type FormEvent } from 'react'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { api, type Category } from '@/lib/api'

type Phase<T> =
  { phase: 'loading' } | { phase: 'ok'; data: T } | { phase: 'error'; message: string }

function messageOf(error: unknown): string {
  return error instanceof Error ? error.message : 'unknown error'
}

export function CategoriesPage() {
  const [state, setState] = useState<Phase<Category[]>>({ phase: 'loading' })
  const [name, setName] = useState('')
  const [creating, setCreating] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [editingId, setEditingId] = useState<string | null>(null)
  const [editingName, setEditingName] = useState('')
  const [confirmingId, setConfirmingId] = useState<string | null>(null)
  const [pendingId, setPendingId] = useState<string | null>(null)

  const load = useCallback(() => {
    api.categories
      .list({ limit: 200 })
      .then((page) => setState({ phase: 'ok', data: page.data }))
      .catch((loadFailure: unknown) =>
        setState({ phase: 'error', message: messageOf(loadFailure) }),
      )
  }, [])

  useEffect(() => {
    load()
  }, [load])

  async function handleCreate(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setError(null)
    const trimmed = name.trim()
    if (!trimmed) {
      setError('Category name is required.')
      return
    }
    setCreating(true)
    try {
      await api.categories.create({ name: trimmed, ownerType: 'user' })
      setName('')
      load()
    } catch (createFailure) {
      setError(messageOf(createFailure))
    } finally {
      setCreating(false)
    }
  }

  async function handleRename(id: string) {
    const trimmed = editingName.trim()
    if (!trimmed) {
      setError('Category name is required.')
      return
    }
    setPendingId(id)
    setError(null)
    try {
      await api.categories.update(id, { name: trimmed })
      setEditingId(null)
      setEditingName('')
      load()
    } catch (renameFailure) {
      setError(messageOf(renameFailure))
    } finally {
      setPendingId(null)
    }
  }

  async function handleDelete(id: string) {
    setPendingId(id)
    setError(null)
    try {
      await api.categories.remove(id)
      setConfirmingId(null)
      load()
    } catch (deleteFailure) {
      setError(messageOf(deleteFailure))
    } finally {
      setPendingId(null)
    }
  }

  return (
    <div>
      <header className="mb-[18px]">
        <h1 className="text-[22px] font-semibold tracking-tight">Categories</h1>
        <p className="mt-1 flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
          <Badge variant="secondary">Personal</Badge>
          <span>— categories in your selected space.</span>
        </p>
      </header>

      <form
        className="mb-5 flex flex-wrap items-center gap-2 rounded-[10px] border border-border bg-card p-3 shadow-sm"
        onSubmit={(event) => void handleCreate(event)}
      >
        <Input
          name="name"
          className="max-w-[240px]"
          placeholder="Category name"
          value={name}
          onChange={(event) => setName(event.target.value)}
          disabled={creating}
        />
        <Button type="submit" disabled={creating}>
          {creating ? 'Adding…' : 'Add category'}
        </Button>
      </form>

      {error ? (
        <p className="mb-4 text-sm text-destructive" role="alert">
          {error}
        </p>
      ) : null}

      {state.phase === 'loading' ? (
        <p className="text-sm text-muted-foreground">Loading categories…</p>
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
          <CardContent className="pt-0">
            <p className="text-sm text-muted-foreground">
              No categories yet. Add one above, then assign it to transactions.
            </p>
          </CardContent>
        </Card>
      ) : (
        <div className="overflow-hidden rounded-[10px] border border-border bg-card shadow-sm">
          {state.data.map((category) => (
            <div
              key={category.id}
              className="flex flex-wrap items-center gap-2 border-b border-border px-4 py-3 last:border-b-0"
            >
              {editingId === category.id ? (
                <>
                  <Input
                    className="max-w-[240px]"
                    value={editingName}
                    onChange={(event) => setEditingName(event.target.value)}
                    disabled={pendingId === category.id}
                    autoFocus
                  />
                  <Button
                    size="sm"
                    onClick={() => void handleRename(category.id)}
                    disabled={pendingId === category.id}
                  >
                    {pendingId === category.id ? 'Saving…' : 'Save'}
                  </Button>
                  <Button
                    size="sm"
                    variant="ghost"
                    onClick={() => {
                      setEditingId(null)
                      setEditingName('')
                    }}
                    disabled={pendingId === category.id}
                  >
                    Cancel
                  </Button>
                </>
              ) : (
                <>
                  <div className="min-w-0 flex-1">
                    <div className="truncate text-sm font-medium">{category.name}</div>
                  </div>
                  {confirmingId === category.id ? (
                    <>
                      <span className="text-xs text-muted-foreground">Delete?</span>
                      <Button
                        size="sm"
                        variant="ghost"
                        onClick={() => setConfirmingId(null)}
                        disabled={pendingId === category.id}
                      >
                        Cancel
                      </Button>
                      <Button
                        size="sm"
                        variant="destructive"
                        onClick={() => void handleDelete(category.id)}
                        disabled={pendingId === category.id}
                      >
                        {pendingId === category.id ? 'Deleting…' : 'Delete'}
                      </Button>
                    </>
                  ) : (
                    <>
                      <Button
                        size="sm"
                        variant="ghost"
                        onClick={() => {
                          setEditingId(category.id)
                          setEditingName(category.name)
                        }}
                      >
                        Rename
                      </Button>
                      <Button
                        size="sm"
                        variant="ghost"
                        className="text-destructive hover:bg-destructive/10 hover:text-destructive"
                        onClick={() => {
                          setError(null)
                          setConfirmingId(category.id)
                        }}
                      >
                        Delete
                      </Button>
                    </>
                  )}
                </>
              )}
            </div>
          ))}
        </div>
      )}

      <p className="mt-2 text-xs text-muted-foreground">
        Deleting a category keeps its transactions; they just lose the category label.
      </p>
    </div>
  )
}
