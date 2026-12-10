import catalog from '@/modules/catalog'
import customers from '@/modules/customers'
import iam from '@/modules/iam'
import inventory from '@/modules/inventory'
import possync from '@/modules/possync'
import reporting from '@/modules/reporting'
import sales from '@/modules/sales'
import settings from '@/modules/settings'

// Each frontend module mirrors a backend module (apiModule) and contributes routes and navigation.
// A module whose backend is disabled disappears from the app.
// reporting comes first so the dashboard is the landing page for people who can see it.
export const modules = [reporting, sales, customers, possync, inventory, catalog, settings, iam]

// Sidebar group order.
export const navGroups = ['Overview', 'Sales', 'Inventory', 'Catalog', 'Reports', 'Access', 'Settings']
