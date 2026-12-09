import { ArrowLeftRight, ClipboardCheck, Landmark, PackageMinus, PackagePlus, Settings2, ShoppingCart, Truck, Warehouse } from 'lucide-react'
import StockPage from './pages/StockPage'
import StockInsPage, { NewStockInPage, StockInPage } from './pages/StockInsPage'
import AdjustmentsPage, { AdjustmentPage, NewAdjustmentPage } from './pages/AdjustmentsPage'
import CountsPage, { CountPage } from './pages/CountsPage'
import ReorderPage from './pages/ReorderPage'
import TransfersPage, { EditTransferPage, NewTransferPage, TransferPage } from './pages/TransfersPage'
import ValuationPage from './pages/ValuationPage'
import SuppliersPage from './pages/SuppliersPage'
import InventorySettingsPage from './pages/InventorySettingsPage'
import { PERM } from './perms'

export default {
  apiModule: 'inventory',
  nav: [
    { group: 'Inventory', to: '/inventory/stock', label: 'Stock', icon: Warehouse },
    { group: 'Inventory', to: '/inventory/stock-ins', label: 'Stock in', icon: PackagePlus },
    { group: 'Inventory', to: '/inventory/adjustments', label: 'Adjustments', icon: PackageMinus },
    { group: 'Inventory', to: '/inventory/transfers', label: 'Transfers', icon: ArrowLeftRight },
    { group: 'Inventory', to: '/inventory/counts', label: 'Stock counts', icon: ClipboardCheck },
    { group: 'Inventory', to: '/inventory/reorder', label: 'Reorder list', icon: ShoppingCart },
    { group: 'Inventory', to: '/inventory/suppliers', label: 'Suppliers', icon: Truck },
    { group: 'Reports', to: '/reports/stock-valuation', label: 'Stock valuation', icon: Landmark },
    { group: 'Settings', to: '/settings/inventory', label: 'Inventory', icon: Settings2, perm: PERM.settings },
  ],
  routes: [
    { path: 'inventory/stock', title: 'Stock', element: <StockPage /> },
    { path: 'inventory/stock-ins', title: 'Stock in', element: <StockInsPage /> },
    { path: 'inventory/stock-ins/new', title: 'New stock in', perm: PERM.stockIn, element: <NewStockInPage /> },
    { path: 'inventory/stock-ins/:id', title: 'Stock in', element: <StockInPage /> },
    { path: 'inventory/adjustments', title: 'Adjustments', element: <AdjustmentsPage /> },
    { path: 'inventory/adjustments/new', title: 'New adjustment', perm: PERM.adjust, element: <NewAdjustmentPage /> },
    { path: 'inventory/adjustments/:id', title: 'Adjustment', element: <AdjustmentPage /> },
    { path: 'inventory/transfers', title: 'Transfers', element: <TransfersPage /> },
    { path: 'inventory/transfers/new', title: 'New transfer', perm: PERM.transfers, element: <NewTransferPage /> },
    { path: 'inventory/transfers/:id', title: 'Transfer', element: <TransferPage /> },
    { path: 'inventory/transfers/:id/edit', title: 'Edit transfer', perm: PERM.transfers, element: <EditTransferPage /> },
    { path: 'inventory/counts', title: 'Stock counts', element: <CountsPage /> },
    { path: 'inventory/counts/:id', title: 'Stock count', element: <CountPage /> },
    { path: 'inventory/reorder', title: 'Reorder list', element: <ReorderPage /> },
    { path: 'inventory/suppliers', title: 'Suppliers', element: <SuppliersPage /> },
    { path: 'reports/stock-valuation', title: 'Stock valuation', element: <ValuationPage /> },
    { path: 'settings/inventory', title: 'Inventory settings', perm: PERM.settings, element: <InventorySettingsPage /> },
  ],
}
