import { useState } from 'react'
import { useMutation } from '@tanstack/react-query'
import { Printer, Trash2 } from 'lucide-react'
import { download } from '@/shared/api/client'
import { useSession } from '@/shared/auth/session'
import { formatMoney } from '@/shared/lib/format'
import { Button, IconButton } from '@/shared/ui/Button'
import { DataTable } from '@/shared/ui/DataTable'
import { ErrorNote, PageHeader, Panel } from '@/shared/ui/Page'
import { ProductPicker } from '@/shared/ui/ProductPicker'
import { useBranches } from '@/app/queries'

export default function LabelsPage() {
  const branchId = useSession((s) => s.branchId)
  const { data: branches } = useBranches()
  const branch = branches?.data.find((b) => b.id === branchId)
  const [items, setItems] = useState([]) // [{ product, copies }]
  const print = useMutation({
    mutationFn: () => download('/catalog/labels', undefined, { method: 'POST', body: { items: items.map((i) => ({ product_id: i.product.id, copies: i.copies })) } }),
  })
  const add = (p) =>
    setItems((xs) => (xs.some((x) => x.product.id === p.id) ? xs.map((x) => (x.product.id === p.id ? { ...x, copies: x.copies + 1 } : x)) : [...xs, { product: p, copies: 1 }]))
  const priceAt = (p) => p.branch_prices?.find((bp) => bp.branch_id === branchId)?.price ?? p.price
  const total = items.reduce((n, i) => n + i.copies, 0)

  const columns = [
    { key: 'sku', header: 'SKU', mono: true, width: 140, cell: (i) => i.product.sku },
    { key: 'name', header: 'Product', cell: (i) => i.product.name },
    { key: 'code', header: 'Barcode on label', mono: true, cell: (i) => i.product.barcodes?.[0] ?? i.product.sku },
    { key: 'price', header: 'Price', align: 'right', cell: (i) => formatMoney(priceAt(i.product)) },
    {
      key: 'copies',
      header: 'Copies',
      align: 'right',
      width: 110,
      cell: (i) => (
        <input
          type="number"
          min={1}
          max={200}
          aria-label={`Copies of ${i.product.name}`}
          value={i.copies}
          onChange={(e) => setItems((xs) => xs.map((x) => (x === i ? { ...x, copies: Math.max(1, Math.min(200, Number(e.target.value) || 1)) } : x)))}
          className="tabular h-7 w-20 rounded-sm border border-border-strong px-2 text-right text-sm"
        />
      ),
    },
    { key: 'remove', header: '', width: 48, cell: (i) => <IconButton icon={Trash2} label={`Remove ${i.product.name}`} onClick={() => setItems((xs) => xs.filter((x) => x !== i))} /> },
  ]

  return (
    <>
      <PageHeader
        description={`Print shelf labels with name, price and barcode on A4 sheets, three across. Prices are for ${branch?.name ?? 'the selected branch'}.`}
        actions={
          <Button variant="primary" icon={Printer} disabled={!items.length} loading={print.isPending} onClick={() => print.mutate()}>
            Download labels{total ? ` (${total})` : ''}
          </Button>
        }
      />
      <div className="flex flex-col gap-4">
        <Panel>
          <div className="max-w-xl">
            <ProductPicker onPick={add} />
          </div>
        </Panel>
        <ErrorNote error={print.error} />
        <DataTable columns={columns} rows={items} rowKey={(i) => i.product.id} empty="Scan or search for products to add them to the sheet." />
      </div>
    </>
  )
}
