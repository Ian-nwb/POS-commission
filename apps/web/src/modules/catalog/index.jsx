import { FolderTree, Package, ScanBarcode, Tag } from 'lucide-react'
import ProductsPage from './pages/ProductsPage'
import CategoriesPage from './pages/CategoriesPage'
import PromosPage from './pages/PromosPage'
import LabelsPage from './pages/LabelsPage'

export default {
  apiModule: 'catalog',
  nav: [
    { group: 'Catalog', to: '/catalog/products', label: 'Products', icon: Package },
    { group: 'Catalog', to: '/catalog/categories', label: 'Categories', icon: FolderTree },
    { group: 'Catalog', to: '/catalog/promos', label: 'Promos', icon: Tag },
    { group: 'Catalog', to: '/catalog/labels', label: 'Labels', icon: ScanBarcode },
  ],
  routes: [
    { path: 'catalog/products', title: 'Products', element: <ProductsPage /> },
    { path: 'catalog/categories', title: 'Categories', element: <CategoriesPage /> },
    { path: 'catalog/promos', title: 'Promos', element: <PromosPage /> },
    { path: 'catalog/labels', title: 'Labels', element: <LabelsPage /> },
  ],
}
