import { useQuery } from '@tanstack/react-query'
import { api, body } from './client'

/** The app's name, contacts and ways to sign in, which anyone may know. */
export const useApp = () =>
  useQuery({
    queryKey: ['app'],
    queryFn: () => body(api.GET('/api/v1/app')),
    staleTime: Infinity,
  })
