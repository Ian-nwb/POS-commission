import { ArrowLeftRight, ClipboardCheck, ClipboardList, Landmark, PackageMinus, PackagePlus, PackageX, Settings2, ShoppingCart, Truck, Warehouse } from 'lucide-react'
import StockPage from './pages/StockPage'
import StockInsPage, { NewStockInPage, StockInPage } from './pages/StockInsPage'
import PurchaseOrdersPage, { EditPurchaseOrderPage, NewPurchaseOrderPage, PurchaseOrderPage } from './pages/PurchaseOrdersPage'
import SupplierReturnsPage, { NewSupplierReturnPage, SupplierReturnPage } from './pages/SupplierReturnsPage'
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
    { group: 'Inventory', to: '/inventory/stock', perm: PERM.reports, label: 'Stock', icon: Warehouse },
    { group: 'Inventory', to: '/inventory/purchase-orders', perm: PERM.reports, label: 'Purchase orders', icon: ClipboardList },
    { group: 'Inventory', to: '/inventory/stock-ins', perm: PERM.reports, label: 'Stock in', icon: PackagePlus },
    { group: 'Inventory', to: '/inventory/supplier-returns', perm: PERM.reports, label: 'Supplier returns', icon: PackageX },
    { group: 'Inventory', to: '/inventory/adjustments', perm: PERM.reports, label: 'Adjustments', icon: PackageMinus },
    { group: 'Inventory', to: '/inventory/transfers', perm: PERM.reports, label: 'Transfers', icon: ArrowLeftRight },
    { group: 'Inventory', to: '/inventory/counts', perm: PERM.reports, label: 'Stock counts', icon: ClipboardCheck },
    { group: 'Inventory', to: '/inventory/reorder', perm: PERM.reports, label: 'Reorder list', icon: ShoppingCart },
    { group: 'Inventory', to: '/inventory/suppliers', perm: PERM.reports, label: 'Suppliers', icon: Truck },
    { group: 'Reports', to: '/reports/stock-valuation', perm: PERM.reports, label: 'Stock valuation', icon: Landmark },
    { group: 'Settings', to: '/settings/inventory', label: 'Inventory', icon: Settings2, perm: PERM.settings },
  ],
  routes: [
    { path: 'inventory/stock', title: 'Stock', perm: PERM.reports, element: <StockPage /> },
    { path: 'inventory/stock-ins', title: 'Stock in', perm: PERM.reports, element: <StockInsPage /> },
    { path: 'inventory/stock-ins/new', title: 'New stock in', perm: PERM.stockIn, element: <NewStockInPage /> },
    { path: 'inventory/stock-ins/:id', title: 'Stock in', perm: PERM.reports, element: <StockInPage /> },
    { path: 'inventory/purchase-orders', title: 'Purchase orders', perm: PERM.reports, element: <PurchaseOrdersPage /> },
    { path: 'inventory/purchase-orders/new', title: 'New purchase order', perm: PERM.stockIn, element: <NewPurchaseOrderPage /> },
    { path: 'inventory/purchase-orders/:id', title: 'Purchase order', perm: PERM.reports, element: <PurchaseOrderPage /> },
    { path: 'inventory/purchase-orders/:id/edit', title: 'Edit purchase order', perm: PERM.stockIn, element: <EditPurchaseOrderPage /> },
    { path: 'inventory/supplier-returns', title: 'Supplier returns', perm: PERM.reports, element: <SupplierReturnsPage /> },
    { path: 'inventory/supplier-returns/new', title: 'New supplier return', perm: PERM.stockIn, element: <NewSupplierReturnPage /> },
    { path: 'inventory/supplier-returns/:id', title: 'Supplier return', perm: PERM.reports, element: <SupplierReturnPage /> },
    { path: 'inventory/adjustments', title: 'Adjustments', perm: PERM.reports, element: <AdjustmentsPage /> },
    { path: 'inventory/adjustments/new', title: 'New adjustment', perm: PERM.adjust, element: <NewAdjustmentPage /> },
    { path: 'inventory/adjustments/:id', title: 'Adjustment', perm: PERM.reports, element: <AdjustmentPage /> },
    { path: 'inventory/transfers', title: 'Transfers', perm: PERM.reports, element: <TransfersPage /> },
    { path: 'inventory/transfers/new', title: 'New transfer', perm: PERM.transfers, element: <NewTransferPage /> },
    { path: 'inventory/transfers/:id', title: 'Transfer', perm: PERM.reports, element: <TransferPage /> },
    { path: 'inventory/transfers/:id/edit', title: 'Edit transfer', perm: PERM.transfers, element: <EditTransferPage /> },
    { path: 'inventory/counts', title: 'Stock counts', perm: PERM.reports, element: <CountsPage /> },
    { path: 'inventory/counts/:id', title: 'Stock count', perm: PERM.reports, element: <CountPage /> },
    { path: 'inventory/reorder', title: 'Reorder list', perm: PERM.reports, element: <ReorderPage /> },
    { path: 'inventory/suppliers', title: 'Suppliers', perm: PERM.reports, element: <SuppliersPage /> },
    { path: 'reports/stock-valuation', title: 'Stock valuation', perm: PERM.reports, element: <ValuationPage /> },
    { path: 'settings/inventory', title: 'Inventory settings', perm: PERM.settings, element: <InventorySettingsPage /> },
  ],
}
