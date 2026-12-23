import { useQuery, type UseQueryResult } from '@tanstack/react-query'
import { api, body, type Schema } from '@/api/client'

/** The website's header and footer. Its key is its table's, so edits show at once. */
export const useSite = (): UseQueryResult<Schema['Site']> =>
  useQuery({
    queryKey: ['cms_site'],
    queryFn: () => body(api.GET('/api/v1/site')),
    staleTime: 5 * 60_000,
  })
