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
    { group: 'Settings', to: '/settings/company', label: 'Company', icon: Building2 },
    { group: 'Settings', to: '/settings/branches', label: 'Branches', icon: Store },
    { group: 'Settings', to: '/settings/branch-setup', label: 'Branch setup', icon: ListChecks },
    { group: 'Settings', to: '/settings/registers', label: 'Registers', icon: Monitor },
    { group: 'Settings', to: '/settings/payment-methods', label: 'Payment methods', icon: Banknote },
    { group: 'Settings', to: '/settings/tax-rates', label: 'Tax rates', icon: ReceiptText },
    { group: 'Settings', to: '/settings/discount-types', label: 'Discount types', icon: Percent },
  ],
  routes: [
    { path: 'settings/company', title: 'Company', element: <CompanyPage /> },
    { path: 'settings/branches', title: 'Branches', element: <BranchesPage /> },
    { path: 'settings/branch-setup', title: 'Branch setup', element: <BranchSetupPage /> },
    { path: 'notifications', title: 'Notifications', element: <NotificationsPage /> },
    { path: 'settings/registers', title: 'Registers', element: <RegistersPage /> },
    { path: 'settings/payment-methods', title: 'Payment methods', element: <PaymentMethodsPage /> },
    { path: 'settings/tax-rates', title: 'Tax rates', element: <TaxRatesPage /> },
    { path: 'settings/discount-types', title: 'Discount types', element: <DiscountTypesPage /> },
  ],
}
