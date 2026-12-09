import { Banknote, Building2, ListChecks, Monitor, Percent, ReceiptText, Store } from 'lucide-react'
import CompanyPage from './pages/CompanyPage'
import NotificationsPage from './pages/NotificationsPage'
import BranchSetupPage from './pages/BranchSetupPage'
import BranchesPage from './pages/BranchesPage'
import RegistersPage from './pages/RegistersPage'
import { DiscountTypesPage, PaymentMethodsPage, TaxRatesPage } from './pages/SalesSettingsPages'
import { PERM } from './perms'

export default {
  apiModule: 'org',
  nav: [
    { group: 'Settings', to: '/settings/company', perm: PERM.settings, label: 'Company', icon: Building2 },
    { group: 'Settings', to: '/settings/branches', perm: PERM.branches, label: 'Branches', icon: Store },
    { group: 'Settings', to: '/settings/branch-setup', perm: PERM.registers, label: 'Branch setup', icon: ListChecks },
    { group: 'Settings', to: '/settings/registers', perm: PERM.registers, label: 'Registers', icon: Monitor },
    { group: 'Settings', to: '/settings/payment-methods', perm: PERM.settings, label: 'Payment methods', icon: Banknote },
    { group: 'Settings', to: '/settings/tax-rates', perm: PERM.settings, label: 'Tax rates', icon: ReceiptText },
    { group: 'Settings', to: '/settings/discount-types', perm: PERM.settings, label: 'Discount types', icon: Percent },
  ],
  routes: [
    { path: 'settings/company', title: 'Company', perm: PERM.settings, element: <CompanyPage /> },
    { path: 'settings/branches', title: 'Branches', perm: PERM.branches, element: <BranchesPage /> },
    { path: 'settings/branch-setup', title: 'Branch setup', perm: PERM.registers, element: <BranchSetupPage /> },
    { path: 'notifications', title: 'Notifications', element: <NotificationsPage /> },
    { path: 'settings/registers', title: 'Registers', perm: PERM.registers, element: <RegistersPage /> },
    { path: 'settings/payment-methods', title: 'Payment methods', perm: PERM.settings, element: <PaymentMethodsPage /> },
    { path: 'settings/tax-rates', title: 'Tax rates', perm: PERM.settings, element: <TaxRatesPage /> },
    { path: 'settings/discount-types', title: 'Discount types', perm: PERM.settings, element: <DiscountTypesPage /> },
  ],
}
