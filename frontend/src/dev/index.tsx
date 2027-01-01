import { createRoot } from 'react-dom/client'
import { Toolbar } from './Toolbar'
import { inTab } from './kept'
import type { Ask } from './panels'
import { createSeen, requestIdOf, type Exchange, type Plan, type Trace } from './traces'

/** Asks the server for something about the traces, and says what it says if it refuses. */
const from = async (address: string, method = 'GET'): Promise<unknown> => {
  const response = await fetch(`/api/dev/traces${address}`, { method })
  const body = (await response.json()) as unknown
  if (!response.ok) throw new Error((body as { title?: string }).title ?? response.statusText)
  return body
}

const ask: Ask = {
  exchange: async (trace) => (await from(`/${trace}/exchange`)) as Exchange,
  explain: async (trace, step) => (await from(`/${trace}/steps/${step}/explain`, 'POST')) as Plan,
}

/**
 * Adds the toolbar to the page. It is an app of its own, so that the real one is the same
 * with it as without it. main.tsx calls this in development only.
 */
export const start = (): void => {
  const store = createSeen(async () => (await from('')) as Trace[], inTab)
  // It is given the requests from before it was listening too.
  new PerformanceObserver((list) => {
    for (const entry of list.getEntries()) {
      const id = requestIdOf(entry)
      if (id && new URL(entry.name).pathname.startsWith('/api/')) store.note(id, entry.name)
    }
  }).observe({ type: 'resource', buffered: true })

  const place = document.createElement('div')
  document.body.append(place)
  createRoot(place).render(<Toolbar store={store} ask={ask} />)
}
