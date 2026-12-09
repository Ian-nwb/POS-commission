import { lazy, Suspense, useEffect } from 'react'
import { createBrowserRouter, Navigate, useLocation } from 'react-router'
import { refreshSession } from '@/shared/api/client'
import { can, useSession } from '@/shared/auth/session'
import { modules } from './registry'
import { AppShell } from './AppShell'
import { useEnabledModules } from './queries'
import LoginPage from '@/modules/iam/pages/LoginPage'
import AccountPage from '@/modules/iam/pages/AccountPage'

// The POS loads separately so the back office never downloads the local database or engine.
const PosApp = lazy(() => import('@/pos/PosApp'))
const CheckPage = lazy(() => import('@/pos/CheckPage'))
const pos = (el) => <Suspense fallback={null}>{el}</Suspense>

// RequireAuth restores the session from the refresh cookie once, then guards the app.
function RequireAuth() {
  const status = useSession((s) => s.status)
  const location = useLocation()
  useEffect(() => {
    if (status === 'loading') refreshSession()
  }, [status])
  if (status === 'loading') return <div className="p-6 text-sm text-ink-muted">Loading…</div>
  if (status === 'anon') return <Navigate to="/login" replace state={{ from: location.pathname }} />
  return <AppShell />
}

function Guard({ perm, apiModule, children }) {
  const principal = useSession((s) => s.principal)
  const enabled = useEnabledModules()
  if (enabled && apiModule && !enabled.includes(apiModule)) return <Denied text="This part of the system is turned off." />
  if (perm && !can(principal, perm)) return <Denied text="You don't have access to this page. Ask an owner or manager for access." />
  return children
}

function Denied({ text }) {
  return <p className="text-sm text-ink-secondary">{text}</p>
}

// Home sends the user to the first page they're allowed to see.
function Home() {
  const principal = useSession((s) => s.principal)
  const first = modules.flatMap((m) => m.nav).find((n) => !n.perm || can(principal, n.perm))
  return <Navigate to={first?.to ?? '/account'} replace />
}

const moduleRoutes = modules.flatMap((m) =>
  m.routes.map((r) => ({
    path: r.path,
    handle: { title: r.title },
    element: (
      <Guard perm={r.perm} apiModule={m.apiModule}>
        {r.element}
      </Guard>
    ),
  })),
)

export const router = createBrowserRouter([
  { path: '/login', element: <LoginPage /> },
  { path: '/pos/check', element: pos(<CheckPage />) },
  { path: '/pos/*', element: pos(<PosApp />) },
  {
    path: '/',
    element: <RequireAuth />,
    children: [
      { index: true, element: <Home /> },
      { path: 'account', element: <AccountPage />, handle: { title: 'My account' } },
      ...moduleRoutes,
      { path: '*', element: <Denied text="Page not found." />, handle: { title: 'Not found' } },
    ],
  },
])
