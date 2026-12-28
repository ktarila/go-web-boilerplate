import { useQuery } from '@tanstack/react-query'
import { api, body } from '@/api/client'

/**
 * What the audit log is about, by table: "User" for users. Each module
 * names its own tables in Go.
 */
export const useSubjects = (): Record<string, string> => {
  const { data } = useQuery({
    queryKey: ['audit-subjects'],
    queryFn: () => body(api.GET('/api/v1/admin/audit/subjects')),
    staleTime: Infinity,
  })
  return Object.fromEntries((data ?? []).map((s) => [s.name, s.label]))
}
