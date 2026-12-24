import { MutationCache, QueryClient } from '@tanstack/react-query'
import { toast } from '@/components/ui/toast'
import { ApiProblem } from './problem'

/**
 * A refusal is an answer and will be the same next time; only faults retry.
 * After any change, what is on screen is asked for again. A change that fails
 * says so: what fieldError has put beside a field is said there, and the rest
 * in the corner. A page that says it all itself sets meta: { quiet: true }.
 */
export const createQueryClient = (): QueryClient => {
  const queryClient: QueryClient = new QueryClient({
    defaultOptions: {
      queries: {
        staleTime: 30_000,
        retry: (failures, error) =>
          failures < 2 && !(error instanceof ApiProblem && error.status < 500),
      },
    },
    mutationCache: new MutationCache({
      onSuccess: () => {
        void queryClient.invalidateQueries()
      },
      onError: (error, _variables, _result, mutation) => {
        if (mutation.meta?.quiet) return
        if (!(error instanceof ApiProblem) || Object.keys(error.fields).length === 0) {
          toast(message(error), 'error')
          return
        }
        // The form draws the error first, and so says which fields it has.
        setTimeout(() => {
          if (error.unshown.length > 0) toast(error.unshown.join(' '), 'error')
        }, DRAWN)
      },
    }),
  })
  return queryClient
}

/** Long enough for a form to have drawn. Too short only says a thing twice. */
const DRAWN = 150

/** What to tell someone about a failure. */
export const message = (error: unknown): string => {
  if (!(error instanceof ApiProblem)) return 'The server could not be reached. Please try again.'
  return error.status >= 500 && error.requestId
    ? `${error.message} Quote ${error.requestId} if it keeps happening.`
    : error.message
}

/** What is wrong with one field of a form, which is to show it. */
export const fieldError = (error: unknown, field: string): string | undefined =>
  error instanceof ApiProblem ? error.field(field) : undefined
