import { useNavigate } from 'react-router'
import { can, useSession } from '@/shared/auth/session'
import { useEnabledModules } from '@/app/queries'
import { DataTable } from '@/shared/ui/DataTable'
import { PageHeader } from '@/shared/ui/Page'
import { GROUPS, REPORTS } from '../reports'

// useAllowed leaves out reports whose module is off or that the user may not open.
export function useAllowed() {
  const principal = useSession((s) => s.principal)
  const enabled = useEnabledModules()
  return (r) => (!enabled || enabled.includes(r.apiModule)) && (!r.perm || can(principal, r.perm))
}

export default function ReportsPage() {
  const navigate = useNavigate()
  const allowed = useAllowed()
  const visible = REPORTS.filter(allowed)
  return (
    <>
      <PageHeader description="Every report covers the branches you can access, or one branch you pick. Each can be exported as CSV or PDF." />
      <div className="flex flex-col gap-6">
        {GROUPS.map((g) => {
          const rows = visible.filter((r) => r.group === g)
          if (!rows.length) return null
          return (
            <section key={g}>
              <h2 className="mb-2 text-[15px] font-semibold">{g}</h2>
              <DataTable
                columns={[
                  { key: 'title', header: 'Report', width: '32%', cell: (r) => <span className="font-medium text-accent">{r.title}</span> },
                  { key: 'description', header: 'Shows', cell: (r) => <span className="text-ink-secondary">{r.description}</span> },
                ]}
                rows={rows}
                rowKey={(r) => r.key}
                onRowClick={(r) => navigate(r.to ?? `/reports/${r.key}`)}
              />
            </section>
          )
        })}
      </div>
    </>
  )
}
