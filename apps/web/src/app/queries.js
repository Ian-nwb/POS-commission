import { useQuery } from '@tanstack/react-query'
import { api } from '@/shared/api/client'

export function useEnabledModules() {
  const { data } = useQuery({ queryKey: ['meta'], queryFn: () => api('/meta'), staleTime: Infinity })
  return data?.modules
}

export function useBranches() {
  return useQuery({ queryKey: ['org', 'branches'], queryFn: () => api('/org/branches') })
}
