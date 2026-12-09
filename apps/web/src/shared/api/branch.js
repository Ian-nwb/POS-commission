import { useQuery } from '@tanstack/react-query'
import { api } from './client'
import { useSession } from '@/shared/auth/session'

// Branch data: the query key holds the branch so switching branch refetches, and invalidating
// [scope, branchId] refreshes everything a module shows for the branch.
export function useBranchQuery(scope, key, path, query, opts) {
  const branchId = useSession((s) => s.branchId)
  return useQuery({ queryKey: [scope, branchId, ...key], queryFn: () => api(path, { query }), enabled: !!branchId, ...opts })
}
