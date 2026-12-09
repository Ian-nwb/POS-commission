import { FileChartColumn, LayoutDashboard } from 'lucide-react'
import DashboardPage from './pages/DashboardPage'
import ReportsPage from './pages/ReportsPage'
import ReportPage from './pages/ReportPage'
import { PERM } from './reports'

export default {
  apiModule: 'reporting',
  nav: [
    { group: 'Overview', to: '/dashboard', label: 'Dashboard', icon: LayoutDashboard, perm: PERM.reports },
    { group: 'Reports', to: '/reports', label: 'All reports', icon: FileChartColumn, perm: PERM.reports },
  ],
  routes: [
    { path: 'dashboard', title: 'Dashboard', perm: PERM.reports, element: <DashboardPage /> },
    { path: 'reports', title: 'Reports', perm: PERM.reports, element: <ReportsPage /> },
    // Each report checks its own module and permission: cash reports need sales.view, not reporting.view.
    { path: 'reports/:key', title: 'Reports', element: <ReportPage /> },
  ],
}
