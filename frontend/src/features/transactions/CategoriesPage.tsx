import { useCallback, useEffect, useState, type FormEvent } from 'react'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { api, type Category, type OwnerType } from '@/lib/api'

import { useSpace } from '@/features/households/SpaceContext'

type Phase<T> =
  { phase: 'loading' } | { phase: 'ok'; data: T } | { phase: 'error'; message: string }

const selectClass =
  'h-8 rounded-lg border border-input bg-transparent px-2.5 text-sm outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 disabled:opacity-50'

function messageOf(error: unknown): string {
  return error instanceof Error ? error.message : 'unknown error'
}

function ownerKeyFrom(ownerType: OwnerType, ownerHouseholdId: string | null): string {
  return ownerType === 'household' && ownerHouseholdId ? `household:${ownerHouseholdId}` : 'user'
}

export function CategoriesPage() {
  const { me, activeSpace, canManageSpace, manageableHouseholds, scopeQuery, ownerLabel } =
    useSpace()

  const [state, setState] = useState<Phase<Category[]>>({ phase: 'loading' })
  const [name, setName] = useState('')
  const [creating, setCreating] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [editingId, setEditingId] = useState<string | null>(null)
  const [editingName, setEditingName] = useState('')
  const [editingOwnerKey, setEditingOwnerKey] = useState('user')
  const [confirmingId, setConfirmingId] = useState<string | null>(null)
  const [pendingId, setPendingId] = useState<string | null>(null)

  const load = useCallback(() => {
    api.categories
      .list({ ...scopeQuery, limit: 200 })
      .then((page) => setState({ phase: 'ok', data: page.data }))
      .catch((loadFailure: unknown) =>
        setState({ phase: 'error', message: messageOf(loadFailure) }),
      )
  }, [scopeQuery])

  useEffect(() => {
    load()
  }, [load])

  const ownerOptions = [
    { key: 'user', label: 'Personal' },
    ...manageableHouseholds.map((household) => ({
      key: `household:${household.id}`,
      label: `Shared · ${household.name}`,
    })),
  ]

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
      const isHousehold = activeSpace.ownerType === 'household'
      await api.categories.create({
        name: trimmed,
        ownerType: activeSpace.ownerType,
        ownerUserId: isHousehold ? null : (me?.id ?? null),
        ownerHouseholdId: isHousehold ? activeSpace.ownerId : null,
      })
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
      const isHousehold = editingOwnerKey.startsWith('household:')
      await api.categories.update(id, {
        name: trimmed,
        ownerType: isHousehold ? 'household' : 'user',
        ownerUserId: isHousehold ? null : (me?.id ?? null),
        ownerHouseholdId: isHousehold ? editingOwnerKey.slice('household:'.length) : null,
      })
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
          <Badge className="border-transparent bg-[#eef2ff] text-[#4f46e5]">
            {activeSpace.label}
          </Badge>
          <span>— categories in your selected space.</span>
        </p>
      </header>

      {canManageSpace ? (
        <form
          aria-label="Add category"
          className="mb-5 flex flex-wrap items-center gap-2 rounded-[10px] border border-border bg-card p-3 shadow-sm"
          onSubmit={(event) => void handleCreate(event)}
        >
          <label htmlFor="new-category-name" className="sr-only">
            Category name
          </label>
          <Input
            id="new-category-name"
            name="name"
            className="max-w-[240px]"
            placeholder="Category name"
            required
            value={name}
            onChange={(event) => setName(event.target.value)}
            disabled={creating}
          />
          <Button type="submit" disabled={creating}>
            {creating ? 'Adding…' : 'Add category'}
          </Button>
        </form>
      ) : (
        <p className="mb-4 text-xs text-muted-foreground">
          Only household owners and admins can add, edit or delete shared categories.
        </p>
      )}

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
            <Button type="button" variant="outline" onClick={load}>
              Try again
            </Button>
          </CardContent>
        </Card>
      ) : state.data.length === 0 ? (
        <Card>
          <CardContent className="pt-0">
            <p className="text-sm text-muted-foreground">
              No categories yet.
              {canManageSpace ? ' Add one above, then assign it to transactions.' : ''}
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
                  <label htmlFor={`edit-cat-${category.id}`} className="sr-only">
                    Category name
                  </label>
                  <Input
                    id={`edit-cat-${category.id}`}
                    className="min-w-[140px] max-w-[220px] flex-1"
                    value={editingName}
                    onChange={(event) => setEditingName(event.target.value)}
                    disabled={pendingId === category.id}
                    autoFocus
                  />
                  {ownerOptions.length > 1 ? (
                    <>
                      <label htmlFor={`edit-cat-owner-${category.id}`} className="sr-only">
                        Category owner
                      </label>
                      <select
                        id={`edit-cat-owner-${category.id}`}
                        className={selectClass}
                        value={editingOwnerKey}
                        onChange={(event) => setEditingOwnerKey(event.target.value)}
                        disabled={pendingId === category.id}
                      >
                        {ownerOptions.map((option) => (
                          <option key={option.key} value={option.key}>
                            {option.label}
                          </option>
                        ))}
                      </select>
                    </>
                  ) : null}
                  <Button
                    type="button"
                    size="sm"
                    onClick={() => void handleRename(category.id)}
                    disabled={pendingId === category.id}
                  >
                    {pendingId === category.id ? 'Saving…' : 'Save'}
                  </Button>
                  <Button
                    type="button"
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
                  <div className="flex min-w-0 flex-1 items-center gap-2">
                    <div className="truncate text-sm font-medium">{category.name}</div>
                    <Badge className="border-transparent bg-[#eef2ff] text-[#4f46e5]">
                      {ownerLabel(category.ownerType, category.ownerHouseholdId)}
                    </Badge>
                  </div>
                  {!canManageSpace ? null : confirmingId === category.id ? (
                    <>
                      <span className="text-xs text-muted-foreground">Delete?</span>
                      <Button
                        type="button"
                        size="sm"
                        variant="ghost"
                        onClick={() => setConfirmingId(null)}
                        disabled={pendingId === category.id}
                      >
                        Cancel
                      </Button>
                      <Button
                        type="button"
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
                        type="button"
                        size="sm"
                        variant="ghost"
                        onClick={() => {
                          setError(null)
                          setEditingId(category.id)
                          setEditingName(category.name)
                          setEditingOwnerKey(
                            ownerKeyFrom(category.ownerType, category.ownerHouseholdId),
                          )
                        }}
                      >
                        Rename
                      </Button>
                      <Button
                        type="button"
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
