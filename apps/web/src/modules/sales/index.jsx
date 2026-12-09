import { CalendarCheck, Clock, Receipt, Settings2, ShieldCheck, TriangleAlert } from 'lucide-react'
import SalesPage, { SalePage } from './pages/SalesPage'
import ShiftsPage, { ShiftPage } from './pages/ShiftsPage'
import DaySummaryPage from './pages/DaySummaryPage'
import ApprovalsPage from './pages/ApprovalsPage'
import ExceptionsPage from './pages/ExceptionsPage'
import SalesSettingsPage from './pages/SalesSettingsPage'
import { PERM } from './perms'

export default {
  apiModule: 'sales',
  nav: [
    { group: 'Sales', to: '/sales/history', label: 'Sales', icon: Receipt, perm: PERM.view },
    { group: 'Sales', to: '/sales/shifts', label: 'Shifts', icon: Clock, perm: PERM.view },
    { group: 'Sales', to: '/sales/end-of-day', label: 'End of day', icon: CalendarCheck, perm: PERM.view },
    { group: 'Sales', to: '/sales/approvals', label: 'Approvals log', icon: ShieldCheck, perm: PERM.view },
    { group: 'Sales', to: '/sales/exceptions', label: 'Sync exceptions', icon: TriangleAlert, perm: PERM.exceptions },
    { group: 'Settings', to: '/settings/sales', label: 'Sales', icon: Settings2, perm: PERM.settings },
  ],
  routes: [
    { path: 'sales/history', title: 'Sales', perm: PERM.view, element: <SalesPage /> },
    { path: 'sales/history/:id', title: 'Sale', perm: PERM.view, element: <SalePage /> },
    { path: 'sales/shifts', title: 'Shifts', perm: PERM.view, element: <ShiftsPage /> },
    { path: 'sales/shifts/:id', title: 'Shift', perm: PERM.view, element: <ShiftPage /> },
    { path: 'sales/end-of-day', title: 'End of day', perm: PERM.view, element: <DaySummaryPage /> },
    { path: 'sales/approvals', title: 'Approvals log', perm: PERM.view, element: <ApprovalsPage /> },
    { path: 'sales/exceptions', title: 'Sync exceptions', perm: PERM.exceptions, element: <ExceptionsPage /> },
    { path: 'settings/sales', title: 'Sales settings', perm: PERM.settings, element: <SalesSettingsPage /> },
  ],
}
