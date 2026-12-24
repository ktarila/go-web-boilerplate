import { queryOptions, useQuery, type UseQueryResult } from '@tanstack/react-query'
import { createContext, use } from 'react'
import { api, type Schema } from '@/api/client'
import { ApiProblem } from '@/api/problem'
import { accessToken, refresh, wasSignedIn } from './session'

export type Me = Schema['Me']

const session = queryOptions<Me | null>({
  queryKey: ['me'],
  queryFn: async () => {
    if (!accessToken() && !(await refresh())) return null
    try {
      const { data } = await api.GET('/api/v1/me')
      return data ?? null
    } catch (error) {
      if (error instanceof ApiProblem && error.status === 401) return null
      throw error
    }
  },
  staleTime: Infinity, // live updates say when it changes
})

/** Who is signed in; null for nobody. */
export const useSession = (): UseQueryResult<Me | null> => useQuery(session)

/**
 * Whether a visitor to a public page is signed in. Until the server has said, as
 * they were last. It is asked only in a browser that someone signed in with.
 */
export const useSignedIn = (): boolean => {
  const before = wasSignedIn()
  const me = useQuery({ ...session, enabled: before }).data
  return me === undefined ? before : me !== null
}

export const MeContext = createContext<Me | null>(null)

/** Who is signed in, on a page that only someone signed in can reach. */
export const useMe = (): Me => {
  const me = use(MeContext)
  if (!me) throw new Error('useMe is for pages inside SignedIn')
  return me
}
