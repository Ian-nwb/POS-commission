import { BookUser } from 'lucide-react'
import CustomersPage from './pages/CustomersPage'
import CustomerPage from './pages/CustomerPage'
import { PERM } from './perms'

export default {
  apiModule: 'customers',
  nav: [{ group: 'Sales', to: '/customers', label: 'Customer accounts', icon: BookUser, perm: PERM.view }],
  routes: [
    { path: 'customers', title: 'Customer accounts', perm: PERM.view, element: <CustomersPage /> },
    { path: 'customers/:id', title: 'Customer account', perm: PERM.view, element: <CustomerPage /> },
  ],
}
