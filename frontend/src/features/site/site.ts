import { useQuery, type UseQueryResult } from '@tanstack/react-query'
import { useMatch } from 'react-router'
import { api, body, type Schema } from '@/api/client'
import { useSignedIn } from '@/auth/me'

/** The website's header and footer. Its key is its table's, so edits show at once. */
export const useSite = (): UseQueryResult<Schema['Site']> =>
  useQuery({
    queryKey: ['cms_site'],
    queryFn: () => body(api.GET('/api/v1/site')),
    staleTime: 5 * 60_000,
  })

export const SIGN_IN: Schema['SiteLink'] = { label: 'Sign in', href: '/login' }

/**
 * A link of the website, as this visitor should see it: one to sign in goes to
 * the app for someone who has. A preview shows what an editor wrote.
 */
export const useSiteLink = (link: Schema['SiteLink']): Schema['SiteLink'] => {
  const signedIn = useSignedIn()
  const preview = useMatch('/preview/:id')
  return signedIn && !preview && link.href === SIGN_IN.href
    ? { label: 'Go to app', href: '/app' }
    : link
}
