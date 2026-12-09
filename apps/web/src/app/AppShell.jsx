import { useEffect, useMemo, useRef, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { NavLink, Outlet, useLocation, useMatches, useNavigate } from 'react-router'
import { Bell, Boxes, ChartColumn, ChevronDown, ChevronRight, KeyRound, LogOut, Settings, ShoppingBag, Tags, PanelLeftClose, PanelLeftOpen, Store, UserRound } from 'lucide-react'
import { api, endSession } from '@/shared/api/client'
import { can, useSession } from '@/shared/auth/session'
import { useCompany } from '@/shared/lib/format'
import { modules, navGroups } from './registry'
import { useBranches, useEnabledModules } from './queries'


// Icons for the menu groups in the collapsed icon rail.
const GROUP_ICONS = { Sales: ShoppingBag, Inventory: Boxes, Catalog: Tags, Reports: ChartColumn, Access: KeyRound, Settings }

export function AppShell() {
  const [collapsed, setCollapsed] = useState(() => localStorage.getItem('pos.nav') === 'collapsed')
  const toggle = () => {
    localStorage.setItem('pos.nav', collapsed ? 'open' : 'collapsed')
    setCollapsed(!collapsed)
  }
  const title = useMatches().findLast((m) => m.handle?.title)?.handle.title ?? ''

  return (
    <div className="flex h-screen overflow-hidden">
      <Sidebar collapsed={collapsed} onToggle={toggle} />
      <div className="flex min-w-0 flex-1 flex-col">
        <header className="flex h-14 shrink-0 items-center justify-between border-b border-border bg-surface px-6">
          <h1 className="text-lg leading-6 font-semibold">{title}</h1>
          <div className="flex items-center gap-3">
            <BranchSwitcher />
            <NotificationBell />
            <UserMenu />
          </div>
        </header>
        <main className="flex-1 overflow-y-auto p-6">
          <Outlet />
        </main>
      </div>
    </div>
  )
}

function Sidebar({ collapsed, onToggle }) {
  const principal = useSession((s) => s.principal)
  const enabled = useEnabledModules()
  const { data: company } = useCompany()
  const items = modules
    .filter((m) => !enabled || enabled.includes(m.apiModule))
    .flatMap((m) => m.nav)
    .filter((n) => !n.perm || can(principal, n.perm))

  // One menu group is open at a time, so the menu fits on a short laptop screen. Going to a
  // page opens its group.
  const { pathname } = useLocation()
  const activeGroup = items.find((n) => pathname === n.to || pathname.startsWith(n.to + '/'))?.group
  const [openGroup, setOpenGroup] = useState(activeGroup)
  const [lastActive, setLastActive] = useState(activeGroup)
  if (activeGroup !== lastActive) {
    setLastActive(activeGroup)
    setOpenGroup(activeGroup)
  }
  const isOpen = (g) => g === openGroup
  const toggleGroup = (g) => setOpenGroup(isOpen(g) ? null : g)

  return (
    <nav aria-label="Main" className={`flex shrink-0 flex-col border-r border-border bg-surface-muted ${collapsed ? 'w-14' : 'w-[232px]'}`}>
      <div className={`flex h-14 shrink-0 items-center gap-2 border-b border-border ${collapsed ? 'justify-center' : 'px-4'}`}>
        <Store size={20} className="shrink-0 text-accent" aria-hidden />
        {!collapsed && <span className="truncate text-sm font-semibold">{company?.name ?? ''}</span>}
      </div>
      <div className="flex-1 overflow-y-auto py-2">
        {navGroups.map((g) => {
          const group = items.filter((n) => n.group === g)
          if (!group.length) return null
          // Single-item groups show their link directly; the others fold, in the icon rail too.
          const foldable = group.length > 1
          const shown = !foldable || isOpen(g)
          const GroupIcon = GROUP_ICONS[g] ?? ChevronRight
          const flagged = !shown && g === activeGroup
          return (
            <div key={g} className={collapsed ? 'py-0.5' : 'mb-1'}>
              {foldable &&
                (collapsed ? (
                  <button
                    type="button"
                    onClick={() => toggleGroup(g)}
                    aria-expanded={shown}
                    aria-label={g}
                    title={g}
                    className={`relative flex h-8 w-full items-center justify-center transition-colors duration-100 hover:bg-border/60 hover:text-ink ${
                      flagged ? 'text-accent before:absolute before:inset-y-1 before:left-0 before:w-0.5 before:bg-accent' : shown ? 'text-ink' : 'text-ink-secondary'
                    }`}
                  >
                    <GroupIcon size={18} aria-hidden />
                  </button>
                ) : (
                  <button
                    type="button"
                    onClick={() => toggleGroup(g)}
                    aria-expanded={shown}
                    className={`flex h-7 w-full items-center justify-between px-4 text-[11px] font-semibold tracking-[0.04em] uppercase transition-colors duration-100 hover:text-ink ${
                      flagged ? 'text-accent' : 'text-ink-muted'
                    }`}
                  >
                    {g}
                    {shown ? <ChevronDown size={16} aria-hidden /> : <ChevronRight size={16} aria-hidden />}
                  </button>
                ))}
              {!foldable && !collapsed && (
                <p className="flex h-7 items-center px-4 text-[11px] font-semibold tracking-[0.04em] uppercase text-ink-muted">{g}</p>
              )}
              {shown && (
                <div className={collapsed && foldable ? 'mx-1.5 my-0.5 overflow-hidden rounded-sm bg-border/50' : undefined}>
                  {group.map((n) => (
                    <NavLink
                      key={n.to}
                      to={n.to}
                      title={collapsed ? n.label : undefined}
                      aria-label={collapsed ? n.label : undefined}
                      className={({ isActive }) =>
                        `relative flex h-8 items-center gap-2.5 text-sm transition-colors duration-100 ${collapsed ? 'justify-center' : 'px-4'} ${
                          isActive
                            ? 'bg-accent-subtle font-medium text-accent before:absolute before:inset-y-0 before:left-0 before:w-0.5 before:bg-accent'
                            : 'text-ink-secondary hover:bg-border/60 hover:text-ink'
                        }`
                      }
                    >
                      <n.icon size={18} className="shrink-0" aria-hidden />
                      {!collapsed && <span className="truncate">{n.label}</span>}
                    </NavLink>
                  ))}
                </div>
              )}
            </div>
          )
        })}
      </div>
      <button
        type="button"
        onClick={onToggle}
        title={collapsed ? 'Expand navigation' : undefined}
        className={`flex h-10 shrink-0 items-center gap-2.5 border-t border-border text-sm text-ink-secondary hover:text-ink ${collapsed ? 'justify-center' : 'px-4'}`}
        aria-label={collapsed ? 'Expand navigation' : 'Collapse navigation'}
      >
        {collapsed ? <PanelLeftOpen size={18} aria-hidden /> : <PanelLeftClose size={18} aria-hidden />}
        {!collapsed && 'Collapse'}
      </button>
    </nav>
  )
}

function BranchSwitcher() {
  const { data, isLoading } = useBranches()
  const branchId = useSession((s) => s.branchId)
  const setBranch = useSession((s) => s.setBranch)
  const branches = useMemo(() => data?.data ?? [], [data])

  // Keep the selection valid: default to the first accessible branch.
  useEffect(() => {
    if (isLoading) return
    if (!branches.some((b) => b.id === branchId)) setBranch(branches[0]?.id ?? null)
  }, [branches, branchId, isLoading, setBranch])

  if (isLoading) return null
  if (!branches.length) return <span className="text-[13px] text-ink-muted">No branches yet</span>
  return (
    <label className="flex items-center gap-2 text-[13px] text-ink-secondary">
      Branch
      <select
        value={branchId ?? ''}
        onChange={(e) => setBranch(e.target.value)}
        className="h-8 max-w-56 rounded-sm border border-border-strong bg-surface px-2 text-sm font-medium text-ink"
      >
        {branches.map((b) => (
          <option key={b.id} value={b.id}>
            {b.name} ({b.code})
          </option>
        ))}
      </select>
    </label>
  )
}

function NotificationBell() {
  const navigate = useNavigate()
  const { data } = useQuery({ queryKey: ['notifications', 'unread'], queryFn: () => api('/org/notifications/unread'), refetchInterval: 60_000 })
  const n = data?.count ?? 0
  return (
    <button
      type="button"
      onClick={() => navigate('/notifications')}
      aria-label={n ? `Notifications, ${n} unread` : 'Notifications'}
      title="Notifications"
      className="relative flex h-8 items-center gap-1.5 rounded-sm px-2 text-sm text-ink-secondary hover:bg-surface-muted hover:text-ink"
    >
      <Bell size={18} aria-hidden />
      {n > 0 && <span className="tabular inline-flex h-5 min-w-5 items-center justify-center rounded-sm bg-danger px-1 text-xs font-medium text-white">{n > 99 ? '99+' : n}</span>}
    </button>
  )
}

function UserMenu() {
  const user = useSession((s) => s.user)
  const [open, setOpen] = useState(false)
  const ref = useRef(null)
  const navigate = useNavigate()

  useEffect(() => {
    if (!open) return
    const close = (e) => !ref.current?.contains(e.target) && setOpen(false)
    const esc = (e) => e.key === 'Escape' && setOpen(false)
    document.addEventListener('mousedown', close)
    document.addEventListener('keydown', esc)
    return () => {
      document.removeEventListener('mousedown', close)
      document.removeEventListener('keydown', esc)
    }
  }, [open])

  const signOut = async () => {
    await endSession()
    navigate('/login')
  }

  return (
    <div ref={ref} className="relative">
      <button
        type="button"
        onClick={() => setOpen(!open)}
        aria-expanded={open}
        className="flex h-8 items-center gap-2 rounded-sm px-2 text-sm hover:bg-surface-muted"
      >
        <UserRound size={18} className="text-ink-secondary" aria-hidden />
        <span className="font-medium">{user?.name}</span>
        <ChevronDown size={16} className="text-ink-muted" aria-hidden />
      </button>
      {open && (
        <div className="absolute right-0 z-30 mt-1 w-52 rounded-md border border-border bg-surface py-1 shadow-float" role="menu">
          <p className="border-b border-border px-3 pt-1 pb-2 text-xs text-ink-muted">Signed in as {user?.username}</p>
          <button type="button" role="menuitem" onClick={() => { setOpen(false); navigate('/account') }} className="flex h-8 w-full items-center gap-2 px-3 text-sm hover:bg-surface-muted">
            <UserRound size={16} aria-hidden /> My account
          </button>
          <button type="button" role="menuitem" onClick={signOut} className="flex h-8 w-full items-center gap-2 px-3 text-sm hover:bg-surface-muted">
            <LogOut size={16} aria-hidden /> Sign out
          </button>
        </div>
      )}
    </div>
  )
}
