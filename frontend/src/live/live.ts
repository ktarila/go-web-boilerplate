import { useEffect } from 'react'
import { useQueryClient, type QueryClient } from '@tanstack/react-query'
import { send } from '@/auth/session'
import { toast } from '@/components/ui/toast'
import { readEvents } from './sse'

/**
 * Keeps what is on screen up to date. The server says only which table has
 * changed; every query's key starts with the table it shows, so this asks
 * for those again.
 */
export const useLive = (): void => {
  const queryClient = useQueryClient()
  useEffect(() => {
    const stop = new AbortController()
    void listen(queryClient, stop.signal)
    return () => {
      stop.abort()
    }
  }, [queryClient])
}

const wait = (ms: number, signal: AbortSignal): Promise<void> =>
  new Promise((resolve) => {
    const timer = setTimeout(resolve, ms)
    signal.addEventListener('abort', () => {
      clearTimeout(timer)
      resolve()
    })
  })

const listen = async (queryClient: QueryClient, signal: AbortSignal): Promise<void> => {
  const changed = collect(queryClient)
  let failures = 0
  // A function, or TypeScript takes the signal never to change.
  const stopped = (): boolean => signal.aborted
  while (!stopped()) {
    try {
      const url = new URL('/api/v1/events', window.location.origin)
      const response = await send(new Request(url, { signal }))
      if (response.status === 401) {
        // Signed out elsewhere. Asking again who this is leads to the sign-in page.
        await queryClient.invalidateQueries({ queryKey: ['me'] })
        return
      }
      if (!response.ok || !response.body) throw new Error(response.statusText)
      failures = 0
      changed('reset') // whatever happened before now was missed
      for await (const { topic } of readEvents(response.body)) changed(topic)
    } catch {
      failures++
    }
    // The server ends each stream within a quarter of an hour; that is normal.
    await wait(Math.min(30_000, 1000 * 2 ** failures) * (0.5 + Math.random() / 2), signal)
  }
}

/** Gathers the changes of a moment, so that a hundred at once is one refetch. */
const collect = (queryClient: QueryClient): ((topic: string) => void) => {
  const topics = new Set<string>()
  let timer: ReturnType<typeof setTimeout> | undefined
  return (topic) => {
    if (topic === 'ping') {
      toast('Live updates are working.')
      return
    }
    topics.add(topic)
    timer ??= setTimeout(() => {
      timer = undefined
      if (topics.has('reset')) void queryClient.invalidateQueries()
      else for (const t of topics) void queryClient.invalidateQueries({ queryKey: [t] })
      void queryClient.invalidateQueries({ queryKey: ['overview'] }) // counts everything
      // A spreadsheet's progress is in its job; the page showing it asks again as the job moves.
      if (topics.has('jobs')) void queryClient.invalidateQueries({ queryKey: ['exports'] })
      // A ticket's page shows its replies, which are a table of their own.
      if (topics.has('ticket_replies'))
        void queryClient.invalidateQueries({ queryKey: ['tickets'] })
      // Settings also show on every page, such as the app's name.
      if (topics.has('settings')) void queryClient.invalidateQueries({ queryKey: ['app'] })
      topics.clear()
    }, 200)
  }
}
