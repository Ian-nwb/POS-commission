import { useQuery } from '@tanstack/react-query'
import { useNavigate } from 'react-router'
import { api } from '@/shared/api/client'
import { useBranchQuery } from '@/shared/api/branch'
import { useBranches, useEnabledModules } from '@/app/queries'
import { useCan, useSession } from '@/shared/auth/session'
import { Badge } from '@/shared/ui/Badge'
import { Button } from '@/shared/ui/Button'
import { PageHeader } from '@/shared/ui/Page'

// The steps to take a new branch live, each checked against the branch's real data.
// Works on the branch selected in the top bar.
export default function BranchSetupPage() {
  const navigate = useNavigate()
  const branchId = useSession((s) => s.branchId)
  const enabled = useEnabledModules() ?? []
  const canUsers = useCan('iam.users.view')
  const canDevices = useCan('possync.devices.manage')
  const { data: branches } = useBranches()
  const branch = (branches?.data ?? []).find((b) => b.id === branchId)

  const registers = useBranchQuery('org', ['registers'], '/org/registers')
  const users = useQuery({
    queryKey: ['iam', 'users', 'branch', branchId],
    queryFn: () => api('/iam/users', { query: { branch: branchId, status: 'active', limit: 1 } }),
    enabled: !!branchId && canUsers,
  })
  const valuation = useQuery({ queryKey: ['inventory', 'valuation'], queryFn: () => api('/inventory/valuation'), enabled: enabled.includes('inventory') })
  const devices = useBranchQuery('possync', ['registers'], '/possync/registers', undefined, { enabled: !!branchId && canDevices && enabled.includes('possync') })

  if (!branch) return <PageHeader description="Select a branch in the top bar to see its setup steps. Add a new branch in Settings, Branches first." />

  const activeRegs = (registers.data?.data ?? []).filter((r) => r.status === 'active').length
  const stocked = valuation.data?.data.find((v) => v.branch_id === branchId)?.products ?? 0
  const synced = (devices.data?.data ?? []).filter((r) => r.device?.last_push_at || r.device?.last_pull_at).length

  const steps = [
    {
      title: 'Branch details',
      done: !!branch.address,
      detail: branch.address ? `${branch.name} (${branch.code}), ${branch.timezone}. The address prints on receipts.` : 'Add the address and phone. They print on receipts and transfer slips.',
      action: ['Edit branches', '/settings/branches'],
    },
    {
      title: 'Registers',
      done: registers.data ? activeRegs > 0 : null,
      detail: activeRegs ? `${activeRegs} active ${activeRegs === 1 ? 'register' : 'registers'}.` : 'Add one register for each counter PC that will sell.',
      action: ['Manage registers', '/settings/registers'],
    },
    {
      title: 'Staff',
      done: !canUsers ? null : users.data ? users.data.total > 0 : null,
      detail: !canUsers
        ? 'You can\'t view users. Ask an Owner to add the branch staff.'
        : users.data?.total
          ? `${users.data.total} active ${users.data.total === 1 ? 'person is' : 'people are'} assigned to this branch.`
          : 'Add the cashiers and the branch manager, give each a PIN for the till, and assign them to this branch.',
      action: canUsers && ['Manage users', '/users'],
    },
    enabled.includes('inventory') && {
      title: 'Opening stock',
      done: valuation.data ? stocked > 0 : null,
      detail: stocked ? `${stocked} products have stock on hand.` : 'Import the opening stock on the Stock page, receive a first delivery, or transfer stock in from another branch.',
      action: ['Go to stock', '/inventory/stock'],
    },
    enabled.includes('possync') && {
      title: 'Counter PC setup',
      done: !canDevices ? null : devices.data ? synced > 0 : null,
      detail: synced
        ? `${synced} ${synced === 1 ? 'register has' : 'registers have'} a PC set up and synced.`
        : 'On each counter PC: create an Edge profile named POS, open this site\'s /pos address in it, install it as an app, set the receipt printer as the default Windows printer, then sign in as a manager to register the PC. Run /pos/check on the PC to confirm.',
      action: canDevices && ['Register status', '/sales/registers'],
    },
  ].filter(Boolean)
  const done = steps.filter((s) => s.done).length

  return (
    <>
      <PageHeader description={`Steps to take ${branch.name} (${branch.code}) live. ${done} of ${steps.length} done. Each step is checked against the branch's data; to set up another branch, select it in the top bar.`} />
      <ol className="rounded-md border border-border bg-surface">
        {steps.map((s, i) => (
          <li key={s.title} className="flex items-start gap-4 border-t border-border px-5 py-4 first:border-t-0">
            <span className="tabular w-5 pt-0.5 text-sm text-ink-muted">{i + 1}</span>
            <div className="min-w-0 flex-1">
              <div className="flex items-center gap-2">
                <h2 className="text-[15px] font-semibold">{s.title}</h2>
                {s.done === true && <Badge tone="success">Done</Badge>}
                {s.done === false && <Badge tone="warning">To do</Badge>}
              </div>
              <p className="mt-1 max-w-3xl text-sm text-ink-secondary">{s.detail}</p>
            </div>
            {s.action && (
              <Button size="sm" onClick={() => navigate(s.action[1])}>
                {s.action[0]}
              </Button>
            )}
          </li>
        ))}
      </ol>
    </>
  )
}
