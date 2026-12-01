import { Link, NavLink, Outlet } from 'react-router-dom'

import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'

import { useAuth } from '@/features/auth/AuthContext'
import { useSpace } from '@/features/households/SpaceContext'

interface NavItem {
  to: string
  label: string
  enabled: boolean
  end?: boolean
}

// Mirrors the mockup sidebar. Screens that have not shipped yet stay visible but
// disabled, so the navigation does not link to dead routes.
const navItems: NavItem[] = [
  { to: '/', label: 'Dashboard', enabled: true, end: true },
  { to: '/accounts', label: 'Accounts', enabled: true },
  { to: '/transactions', label: 'Transactions', enabled: true },
  { to: '/investments', label: 'Investments', enabled: false },
  { to: '/categories', label: 'Categories', enabled: true },
  { to: '/households', label: 'Households', enabled: true },
  { to: '/connect', label: 'Connect', enabled: false },
  { to: '/reconcile', label: 'Reconcile', enabled: false },
]

const navItemClass =
  'shrink-0 whitespace-nowrap rounded-lg px-3 py-2.5 text-sm font-medium transition-colors'

function firstString(...values: unknown[]): string | undefined {
  for (const value of values) {
    if (typeof value === 'string' && value.trim()) return value.trim()
  }
  return undefined
}

function initialsOf(value: string): string {
  const words = value.trim().split(/\s+/).filter(Boolean).slice(0, 2)
  if (words.length === 0) return '?'
  return words.map((word) => word[0]?.toUpperCase() ?? '').join('')
}

export function AppLayout() {
  const { session, signOut } = useAuth()
  const { me, households, activeSpace, selectSpace } = useSpace()
  const user = session?.user
  const email = user?.email ?? me?.email ?? ''
  const metadata = user?.user_metadata ?? {}
  const displayName =
    firstString(metadata.display_name, metadata.full_name, metadata.name, me?.displayName) ??
    email.split('@')[0] ??
    'Signed in'

  const personalKey = `user:${me?.id ?? ''}`
  const spaceOptions = [
    { key: personalKey, label: 'Personal', ownerType: 'user' as const, ownerId: me?.id ?? '' },
    ...households.map((household) => ({
      key: `household:${household.id}`,
      label: household.name,
      ownerType: 'household' as const,
      ownerId: household.id,
    })),
  ]

  return (
    <div className="flex min-h-svh flex-col bg-background text-foreground md:h-svh md:flex-row md:overflow-hidden">
      <aside className="flex shrink-0 flex-col gap-3 bg-[#0f172a] px-3.5 py-[18px] text-[#cbd5e1] md:h-svh md:w-[232px] md:min-w-[232px] md:gap-[18px] md:overflow-y-auto">
        <div className="flex flex-wrap items-center justify-between gap-3 md:flex-col md:items-stretch md:gap-[18px]">
          <Link
            to="/"
            className="px-2 py-1 text-lg font-bold tracking-tight text-white"
            aria-label="Fintrack dashboard"
          >
            Fintrack
          </Link>

          <div className="flex min-w-[160px] flex-col gap-1 px-2">
            <label
              htmlFor="owner-context"
              className="text-[10px] font-semibold tracking-[0.05em] text-[#64748b] uppercase"
            >
              Viewing
            </label>
            <select
              id="owner-context"
              value={activeSpace.key}
              onChange={(event) => {
                const chosen = spaceOptions.find((option) => option.key === event.target.value)
                if (chosen) selectSpace(chosen.ownerType, chosen.ownerId)
              }}
              className="w-full rounded-lg border border-white/15 bg-white/[0.06] px-2 py-[7px] text-sm font-semibold text-white outline-none focus:border-[#4f46e5]"
            >
              {spaceOptions.map((option) => (
                <option key={option.key} value={option.key} className="text-[#1e2430]">
                  {option.label}
                </option>
              ))}
            </select>
          </div>
        </div>

        <nav className="flex gap-1 overflow-x-auto md:flex-1 md:flex-col md:gap-0.5 md:overflow-visible">
          {navItems.map((item) =>
            item.enabled ? (
              <NavLink
                key={item.label}
                to={item.to}
                end={item.end}
                className={({ isActive }) =>
                  cn(
                    navItemClass,
                    isActive
                      ? 'bg-[#4f46e5] text-white'
                      : 'text-[#cbd5e1] hover:bg-white/[0.06] hover:text-white',
                  )
                }
              >
                {item.label}
              </NavLink>
            ) : (
              <span
                key={item.label}
                aria-disabled="true"
                title="Coming in a later part"
                className={cn(navItemClass, 'cursor-not-allowed text-[#64748b]/70')}
              >
                {item.label}
              </span>
            ),
          )}
        </nav>

        <div className="flex flex-wrap items-center gap-2.5 border-t border-white/[0.08] pt-3 md:mt-auto md:pt-3.5">
          <div className="grid size-[34px] shrink-0 place-items-center rounded-full bg-[#4f46e5] text-[13px] font-bold text-white">
            {initialsOf(displayName || email)}
          </div>
          <div className="min-w-0 flex-1">
            <div className="truncate text-[13px] font-semibold text-white">{displayName}</div>
            <div className="truncate text-[11px] text-[#64748b]">{email}</div>
          </div>
          <div className="mt-1.5 flex w-full gap-1.5">
            <Button
              variant="ghost"
              size="sm"
              className="h-8 w-full flex-1 border border-white/15 text-[#cbd5e1] hover:bg-white/10 hover:text-white"
              onClick={() => void signOut()}
            >
              Sign out
            </Button>
          </div>
        </div>
      </aside>

      <main className="min-w-0 flex-1 md:overflow-y-auto">
        <div className="mx-auto w-full max-w-[1060px] px-5 py-6 md:px-[30px] md:py-[26px]">
          <Outlet />
        </div>
      </main>
    </div>
  )
}
