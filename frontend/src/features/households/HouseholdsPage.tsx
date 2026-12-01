import { useCallback, useEffect, useState, type FormEvent } from 'react'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { api, type Household, type HouseholdMember, type HouseholdRole } from '@/lib/api'

import { useSpace } from './SpaceContext'

const ROLES: HouseholdRole[] = ['owner', 'admin', 'member']

const selectClass =
  'h-8 rounded-lg border border-input bg-transparent px-2.5 text-sm outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 disabled:opacity-50'

type Phase<T> =
  { phase: 'loading' } | { phase: 'ok'; data: T } | { phase: 'error'; message: string }

interface HouseholdBundle {
  household: Household
  members: HouseholdMember[]
}

interface InviteDraft {
  email: string
  role: HouseholdRole
}

function messageOf(error: unknown): string {
  return error instanceof Error ? error.message : 'unknown error'
}

export function HouseholdsPage() {
  const { me, refreshHouseholds } = useSpace()

  const [state, setState] = useState<Phase<HouseholdBundle[]>>({ phase: 'loading' })
  const [newName, setNewName] = useState('')
  const [creating, setCreating] = useState(false)
  const [pageError, setPageError] = useState<string | null>(null)
  const [householdErrors, setHouseholdErrors] = useState<Record<string, string | null>>({})

  const [renamingId, setRenamingId] = useState<string | null>(null)
  const [renamingName, setRenamingName] = useState('')
  const [deletingHouseholdId, setDeletingHouseholdId] = useState<string | null>(null)

  const [invites, setInvites] = useState<Record<string, InviteDraft>>({})
  const [invitingId, setInvitingId] = useState<string | null>(null)
  const [confirmRemoveKey, setConfirmRemoveKey] = useState<string | null>(null)
  const [pendingKey, setPendingKey] = useState<string | null>(null)

  const fetchBundles = useCallback(() => {
    return api.households
      .list({ limit: 200 })
      .then((page) =>
        Promise.all(
          page.data.map((household) =>
            api.households
              .listMembers(household.id, { limit: 200 })
              .then((membersPage) => ({ household, members: membersPage.data })),
          ),
        ),
      )
  }, [])

  const load = useCallback(() => {
    return fetchBundles()
      .then((bundles) => setState({ phase: 'ok', data: bundles }))
      .catch((error: unknown) => setState({ phase: 'error', message: messageOf(error) }))
  }, [fetchBundles])

  useEffect(() => {
    let active = true
    fetchBundles()
      .then((bundles) => {
        if (active) setState({ phase: 'ok', data: bundles })
      })
      .catch((error: unknown) => {
        if (active) setState({ phase: 'error', message: messageOf(error) })
      })
    return () => {
      active = false
    }
  }, [fetchBundles])

  function setHouseholdError(householdId: string, message: string | null) {
    setHouseholdErrors((previous) => ({ ...previous, [householdId]: message }))
  }

  function inviteFor(householdId: string): InviteDraft {
    return invites[householdId] ?? { email: '', role: 'member' }
  }

  function updateInvite(householdId: string, patch: Partial<InviteDraft>) {
    setInvites((previous) => ({
      ...previous,
      [householdId]: { ...(previous[householdId] ?? { email: '', role: 'member' }), ...patch },
    }))
  }

  async function handleCreateHousehold(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setPageError(null)
    const trimmed = newName.trim()
    if (!trimmed) {
      setPageError('Household name is required.')
      return
    }
    setCreating(true)
    try {
      await api.households.create({ name: trimmed })
      setNewName('')
      await Promise.all([load(), refreshHouseholds()])
    } catch (error) {
      setPageError(messageOf(error))
    } finally {
      setCreating(false)
    }
  }

  async function handleRenameHousehold(householdId: string) {
    const trimmed = renamingName.trim()
    if (!trimmed) {
      setHouseholdError(householdId, 'Household name is required.')
      return
    }
    setPendingKey(`rename:${householdId}`)
    setHouseholdError(householdId, null)
    try {
      await api.households.update(householdId, { name: trimmed })
      setRenamingId(null)
      setRenamingName('')
      await Promise.all([load(), refreshHouseholds()])
    } catch (error) {
      setHouseholdError(householdId, messageOf(error))
    } finally {
      setPendingKey(null)
    }
  }

  async function handleDeleteHousehold(householdId: string) {
    setPendingKey(`delete:${householdId}`)
    setHouseholdError(householdId, null)
    try {
      await api.households.remove(householdId)
      setDeletingHouseholdId(null)
      await Promise.all([load(), refreshHouseholds()])
    } catch (error) {
      setHouseholdError(householdId, messageOf(error))
    } finally {
      setPendingKey(null)
    }
  }

  async function handleAddMember(event: FormEvent<HTMLFormElement>, householdId: string) {
    event.preventDefault()
    setHouseholdError(householdId, null)
    const draft = inviteFor(householdId)
    const email = draft.email.trim()
    if (!email) {
      setHouseholdError(householdId, 'Email is required.')
      return
    }
    setInvitingId(householdId)
    try {
      await api.households.addMember(householdId, { email, role: draft.role })
      updateInvite(householdId, { email: '', role: 'member' })
      await load()
    } catch (error) {
      setHouseholdError(householdId, messageOf(error))
    } finally {
      setInvitingId(null)
    }
  }

  async function handleRoleChange(householdId: string, userId: string, role: HouseholdRole) {
    const key = `role:${householdId}:${userId}`
    setPendingKey(key)
    setHouseholdError(householdId, null)
    try {
      await api.households.updateMemberRole(householdId, userId, role)
      await Promise.all([load(), refreshHouseholds()])
    } catch (error) {
      setHouseholdError(householdId, messageOf(error))
    } finally {
      setPendingKey(null)
    }
  }

  async function handleRemoveMember(householdId: string, userId: string) {
    const key = `remove:${householdId}:${userId}`
    setPendingKey(key)
    setHouseholdError(householdId, null)
    try {
      await api.households.removeMember(householdId, userId)
      setConfirmRemoveKey(null)
      await Promise.all([load(), refreshHouseholds()])
    } catch (error) {
      setHouseholdError(householdId, messageOf(error))
    } finally {
      setPendingKey(null)
    }
  }

  return (
    <div>
      <header className="mb-[18px]">
        <h1 className="text-[22px] font-semibold tracking-tight">Households</h1>
        <p className="mt-1 text-sm text-muted-foreground">
          Share accounts and categories with people you trust. Switch spaces from the sidebar.
        </p>
      </header>

      <form
        aria-label="Create household"
        className="mb-5 flex flex-wrap items-center gap-2 rounded-[10px] border border-border bg-card p-3 shadow-sm"
        onSubmit={(event) => void handleCreateHousehold(event)}
      >
        <label htmlFor="new-household-name" className="sr-only">
          Household name
        </label>
        <Input
          id="new-household-name"
          name="name"
          className="max-w-[240px]"
          placeholder="Household name"
          required
          value={newName}
          onChange={(event) => setNewName(event.target.value)}
          disabled={creating}
        />
        <Button type="submit" disabled={creating}>
          {creating ? 'Creating…' : 'Create household'}
        </Button>
      </form>

      {pageError ? (
        <p className="mb-4 text-sm text-destructive" role="alert">
          {pageError}
        </p>
      ) : null}

      {state.phase === 'loading' ? (
        <p className="text-sm text-muted-foreground">Loading households…</p>
      ) : state.phase === 'error' ? (
        <Card>
          <CardContent className="space-y-3 pt-0">
            <p className="text-sm text-destructive">{state.message}</p>
            <Button type="button" variant="outline" onClick={() => void load()}>
              Try again
            </Button>
          </CardContent>
        </Card>
      ) : state.data.length === 0 ? (
        <Card>
          <CardContent className="pt-0">
            <p className="text-sm text-muted-foreground">No households yet — create one above.</p>
          </CardContent>
        </Card>
      ) : (
        <div className="space-y-6">
          {state.data.map(({ household, members }) => {
            const callerRole = household.role ?? 'member'
            const isOwner = callerRole === 'owner'
            const canManage = isOwner || callerRole === 'admin'
            const hhError = householdErrors[household.id]
            const draft = inviteFor(household.id)
            const sectionHeadingId = `household-heading-${household.id}`

            return (
              <section key={household.id} aria-labelledby={sectionHeadingId}>
                <div className="mb-2.5 flex flex-wrap items-center justify-between gap-2">
                  {renamingId === household.id ? (
                    <div className="flex flex-wrap items-center gap-2">
                      <label htmlFor={`rename-${household.id}`} className="sr-only">
                        Household name
                      </label>
                      <Input
                        id={`rename-${household.id}`}
                        className="max-w-[240px]"
                        value={renamingName}
                        onChange={(event) => setRenamingName(event.target.value)}
                        disabled={pendingKey === `rename:${household.id}`}
                        autoFocus
                      />
                      <Button
                        type="button"
                        size="sm"
                        onClick={() => void handleRenameHousehold(household.id)}
                        disabled={pendingKey === `rename:${household.id}`}
                      >
                        {pendingKey === `rename:${household.id}` ? 'Saving…' : 'Save'}
                      </Button>
                      <Button
                        type="button"
                        size="sm"
                        variant="ghost"
                        onClick={() => {
                          setRenamingId(null)
                          setRenamingName('')
                        }}
                        disabled={pendingKey === `rename:${household.id}`}
                      >
                        Cancel
                      </Button>
                    </div>
                  ) : (
                    <div className="flex items-center gap-2">
                      <h2
                        id={sectionHeadingId}
                        className="text-[15px] font-semibold tracking-tight"
                      >
                        {household.name}
                      </h2>
                      <Badge variant="secondary">{callerRole}</Badge>
                    </div>
                  )}

                  {renamingId !== household.id && canManage ? (
                    <div className="flex items-center gap-1">
                      {deletingHouseholdId === household.id ? (
                        <>
                          <span className="text-xs text-muted-foreground">Delete household?</span>
                          <Button
                            type="button"
                            size="sm"
                            variant="ghost"
                            onClick={() => setDeletingHouseholdId(null)}
                            disabled={pendingKey === `delete:${household.id}`}
                          >
                            Cancel
                          </Button>
                          <Button
                            type="button"
                            size="sm"
                            variant="destructive"
                            onClick={() => void handleDeleteHousehold(household.id)}
                            disabled={pendingKey === `delete:${household.id}`}
                          >
                            {pendingKey === `delete:${household.id}` ? 'Deleting…' : 'Delete'}
                          </Button>
                        </>
                      ) : (
                        <>
                          <Button
                            type="button"
                            size="sm"
                            variant="ghost"
                            onClick={() => {
                              setHouseholdError(household.id, null)
                              setRenamingId(household.id)
                              setRenamingName(household.name)
                            }}
                          >
                            Rename
                          </Button>
                          {isOwner ? (
                            <Button
                              type="button"
                              size="sm"
                              variant="ghost"
                              className="text-destructive hover:bg-destructive/10 hover:text-destructive"
                              onClick={() => {
                                setHouseholdError(household.id, null)
                                setDeletingHouseholdId(household.id)
                              }}
                            >
                              Delete
                            </Button>
                          ) : null}
                        </>
                      )}
                    </div>
                  ) : null}
                </div>

                {hhError ? (
                  <p className="mb-2.5 text-sm text-destructive" role="alert">
                    {hhError}
                  </p>
                ) : null}

                <div
                  tabIndex={0}
                  role="region"
                  aria-labelledby={sectionHeadingId}
                  className="overflow-x-auto rounded-[10px] border border-border bg-card shadow-sm"
                >
                  <table className="w-full min-w-[460px] text-sm">
                    <thead className="bg-muted text-left text-[11px] tracking-[0.04em] text-muted-foreground uppercase">
                      <tr>
                        <th className="px-3 py-2.5 font-semibold">Member</th>
                        <th className="px-3 py-2.5 font-semibold">Email</th>
                        <th className="px-3 py-2.5 font-semibold">Role</th>
                        <th className="px-3 py-2.5 text-right font-semibold">
                          <span className="sr-only">Actions</span>
                        </th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-border">
                      {members.map((member) => {
                        const isSelf = member.userId === me?.id
                        const memberKey = `${household.id}:${member.userId}`
                        const canEditRole = canManage && (isOwner || member.role !== 'owner')
                        const canRemove =
                          !isSelf && canManage && (isOwner || member.role !== 'owner')
                        const isBusy =
                          pendingKey === `role:${memberKey}` || pendingKey === `remove:${memberKey}`

                        return (
                          <tr key={member.userId} className="align-middle hover:bg-muted/60">
                            <td className="px-3 py-2.5 font-medium">
                              {member.user.displayName || member.user.email}
                              {isSelf ? (
                                <span className="ml-1.5 font-normal text-muted-foreground">
                                  (you)
                                </span>
                              ) : null}
                            </td>
                            <td className="px-3 py-2.5 text-muted-foreground">
                              {member.user.email}
                            </td>
                            <td className="px-3 py-2.5">
                              <label htmlFor={`role-${memberKey}`} className="sr-only">
                                Role for {member.user.displayName || member.user.email}
                              </label>
                              <select
                                id={`role-${memberKey}`}
                                className={`${selectClass} min-w-[110px]`}
                                value={member.role}
                                disabled={!canEditRole || isBusy}
                                onChange={(event) =>
                                  void handleRoleChange(
                                    household.id,
                                    member.userId,
                                    event.target.value as HouseholdRole,
                                  )
                                }
                              >
                                {ROLES.map((role) => (
                                  <option
                                    key={role}
                                    value={role}
                                    disabled={role === 'owner' && !isOwner}
                                  >
                                    {role}
                                  </option>
                                ))}
                              </select>
                            </td>
                            <td className="px-3 py-2.5">
                              <div className="flex items-center justify-end gap-1">
                                {canRemove ? (
                                  confirmRemoveKey === memberKey ? (
                                    <>
                                      <span className="text-xs text-muted-foreground">Remove?</span>
                                      <Button
                                        type="button"
                                        size="sm"
                                        variant="ghost"
                                        onClick={() => setConfirmRemoveKey(null)}
                                        disabled={isBusy}
                                      >
                                        Cancel
                                      </Button>
                                      <Button
                                        type="button"
                                        size="sm"
                                        variant="destructive"
                                        onClick={() =>
                                          void handleRemoveMember(household.id, member.userId)
                                        }
                                        disabled={isBusy}
                                      >
                                        {pendingKey === `remove:${memberKey}`
                                          ? 'Removing…'
                                          : 'Remove'}
                                      </Button>
                                    </>
                                  ) : (
                                    <Button
                                      type="button"
                                      size="sm"
                                      variant="ghost"
                                      className="text-destructive hover:bg-destructive/10 hover:text-destructive"
                                      onClick={() => {
                                        setHouseholdError(household.id, null)
                                        setConfirmRemoveKey(memberKey)
                                      }}
                                    >
                                      Remove
                                    </Button>
                                  )
                                ) : null}
                              </div>
                            </td>
                          </tr>
                        )
                      })}
                    </tbody>
                  </table>
                </div>

                {canManage ? (
                  <form
                    aria-label={`Add member to ${household.name}`}
                    className="mt-2.5 flex flex-wrap items-center gap-2 rounded-[10px] border border-border bg-card p-3 shadow-sm"
                    onSubmit={(event) => void handleAddMember(event, household.id)}
                  >
                    <label htmlFor={`invite-email-${household.id}`} className="sr-only">
                      Member email
                    </label>
                    <Input
                      id={`invite-email-${household.id}`}
                      name="email"
                      type="email"
                      autoComplete="email"
                      autoCorrect="off"
                      autoCapitalize="none"
                      spellCheck={false}
                      className="max-w-[240px]"
                      placeholder="member@example.com"
                      required
                      value={draft.email}
                      onChange={(event) =>
                        updateInvite(household.id, { email: event.target.value })
                      }
                      disabled={invitingId === household.id}
                    />
                    <label htmlFor={`invite-role-${household.id}`} className="sr-only">
                      Member role
                    </label>
                    <select
                      id={`invite-role-${household.id}`}
                      name="role"
                      className={selectClass}
                      value={draft.role}
                      onChange={(event) =>
                        updateInvite(household.id, {
                          role: event.target.value as HouseholdRole,
                        })
                      }
                      disabled={invitingId === household.id}
                    >
                      {ROLES.map((role) => (
                        <option key={role} value={role} disabled={role === 'owner' && !isOwner}>
                          {role}
                        </option>
                      ))}
                    </select>
                    <Button type="submit" variant="outline" disabled={invitingId === household.id}>
                      {invitingId === household.id ? 'Adding…' : 'Add member'}
                    </Button>
                    <span className="text-xs text-muted-foreground">
                      Adds a member directly by email.
                    </span>
                  </form>
                ) : (
                  <p className="mt-2 text-xs text-muted-foreground">
                    Only household owners and admins can manage members.
                  </p>
                )}
              </section>
            )
          })}
        </div>
      )}
    </div>
  )
}
