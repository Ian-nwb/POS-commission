import { MonitorSmartphone } from 'lucide-react'
import RegistersPage from './pages/RegistersPage'

const PERM_DEVICES = 'possync.devices.manage'

export default {
  apiModule: 'possync',
  nav: [{ group: 'Sales', to: '/sales/registers', label: 'Register status', icon: MonitorSmartphone, perm: PERM_DEVICES }],
  routes: [{ path: 'sales/registers', title: 'Register status', perm: PERM_DEVICES, element: <RegistersPage /> }],
}
