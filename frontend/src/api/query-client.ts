import { MutationCache, QueryClient } from '@tanstack/react-query'
import { toast } from '@/components/ui/toast'
import { ApiProblem } from './problem'

/**
 * A refusal is an answer and will be the same next time; only faults retry.
 * After any change, what is on screen is asked for again. A change that fails
 * says so, unless the form says it beside the field (or itself, with
 * meta: { quiet: true }).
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
        const shown = error instanceof ApiProblem && Object.keys(error.fields).length > 0
        if (!shown && !mutation.meta?.quiet) toast(message(error), 'error')
      },
    }),
  })
  return queryClient
}

/** What to tell someone about a failure. */
export const message = (error: unknown): string => {
  if (!(error instanceof ApiProblem)) return 'The server could not be reached. Please try again.'
  return error.status >= 500 && error.requestId
    ? `${error.message} Quote ${error.requestId} if it keeps happening.`
    : error.message
}

/** What is wrong with one field of a form. */
export const fieldError = (error: unknown, field: string): string | undefined =>
  error instanceof ApiProblem ? error.fields[field] : undefined
