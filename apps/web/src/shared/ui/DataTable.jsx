import { ArrowDown, ArrowUp, ArrowUpDown, ChevronLeft, ChevronRight } from 'lucide-react'
import { IconButton } from './Button'

/**
 * columns: [{ key, header, cell?: row => node, sortable?, align?: 'right', mono?, width? }]
 * sort: { key, dir: 'asc'|'desc' }, onSort(key)
 * pagination: { page, limit, total, onPage(n) }
 */
export function DataTable({ columns, rows, loading, error, empty, sort, onSort, pagination, onRowClick, rowKey = (r) => r.id }) {
  return (
    <div className="rounded-md border border-border bg-surface">
      <div className="overflow-x-auto">
        <table className="w-full border-collapse text-sm">
          <thead>
            <tr className="bg-surface-muted">
              {columns.map((c) => (
                <th
                  key={c.key}
                  style={{ width: c.width }}
                  className={`h-9 border-b border-border px-3 text-[11px] font-semibold tracking-[0.04em] uppercase text-ink-secondary ${c.align === 'right' ? 'text-right' : 'text-left'}`}
                  aria-sort={sort?.key === c.key ? (sort.dir === 'asc' ? 'ascending' : 'descending') : undefined}
                >
                  {c.sortable && onSort ? (
                    <button type="button" onClick={() => onSort(c.key)} className="inline-flex items-center gap-1 uppercase hover:text-ink">
                      {c.header}
                      {sort?.key === c.key ? (sort.dir === 'asc' ? <ArrowUp size={12} /> : <ArrowDown size={12} />) : <ArrowUpDown size={12} className="opacity-50" />}
                    </button>
                  ) : (
                    c.header
                  )}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {loading &&
              Array.from({ length: 6 }, (_, i) => (
                <tr key={i} className="h-10 border-b border-border last:border-0">
                  {columns.map((c) => (
                    <td key={c.key} className="px-3">
                      <div className="h-3 w-2/3 animate-pulse rounded-sm bg-surface-muted" />
                    </td>
                  ))}
                </tr>
              ))}
            {!loading && error && (
              <tr>
                <td colSpan={columns.length} className="px-3 py-6 text-sm text-danger">{error.message}</td>
              </tr>
            )}
            {!loading && !error && rows?.length === 0 && (
              <tr>
                <td colSpan={columns.length} className="px-3 py-8 text-sm text-ink-secondary">{empty}</td>
              </tr>
            )}
            {!loading &&
              !error &&
              rows?.map((r) => (
                <tr
                  key={rowKey(r)}
                  onClick={onRowClick ? () => onRowClick(r) : undefined}
                  className={`h-10 border-b border-border last:border-0 ${onRowClick ? 'cursor-pointer hover:bg-surface-muted' : ''}`}
                >
                  {columns.map((c) => (
                    <td
                      key={c.key}
                      className={`px-3 ${c.align === 'right' ? 'text-right tabular' : ''} ${c.mono ? 'font-mono text-[13px]' : ''}`}
                    >
                      {c.cell ? c.cell(r) : r[c.key]}
                    </td>
                  ))}
                </tr>
              ))}
          </tbody>
        </table>
      </div>
      {pagination && <Pager {...pagination} />}
    </div>
  )
}

function Pager({ page, limit, total, onPage }) {
  const pages = Math.max(1, Math.ceil(total / limit))
  const from = total === 0 ? 0 : (page - 1) * limit + 1
  const to = Math.min(page * limit, total)
  return (
    <div className="flex h-10 items-center justify-between border-t border-border px-3 text-xs text-ink-secondary">
      <span className="tabular">
        Showing {from}–{to} of {total}
      </span>
      <div className="flex items-center gap-1">
        <span className="tabular mr-2">
          Page {page} of {pages}
        </span>
        <IconButton icon={ChevronLeft} label="Previous page" disabled={page <= 1} onClick={() => onPage(page - 1)} className="disabled:opacity-40" />
        <IconButton icon={ChevronRight} label="Next page" disabled={page >= pages} onClick={() => onPage(page + 1)} className="disabled:opacity-40" />
      </div>
    </div>
  )
}

// useSortToggle cycles a column through asc -> desc.
export function nextSort(sort, key) {
  return sort?.key === key && sort.dir === 'asc' ? { key, dir: 'desc' } : { key, dir: 'asc' }
}

export const sortParam = (sort) => (sort ? `${sort.dir === 'desc' ? '-' : ''}${sort.key}` : undefined)

// sortRows sorts small client-side lists.
export function sortRows(rows, sort) {
  if (!rows || !sort) return rows
  const dir = sort.dir === 'desc' ? -1 : 1
  return [...rows].sort((a, b) => {
    const x = a[sort.key] ?? ''
    const y = b[sort.key] ?? ''
    return (typeof x === 'number' && typeof y === 'number' ? x - y : String(x).localeCompare(String(y))) * dir
  })
}
