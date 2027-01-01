import { createRoot } from 'react-dom/client'
import { Toolbar } from './Toolbar'
import { createSeen, requestIdOf, type Trace } from './traces'

/**
 * Adds the toolbar to the page. It is an app of its own, so that the real one is the same
 * with it as without it. main.tsx calls this in development only.
 */
export const start = (): void => {
  const store = createSeen(async () => {
    const response = await fetch('/api/dev/traces')
    if (!response.ok) throw new Error(response.statusText)
    return (await response.json()) as Trace[]
  })
  // It is given the requests from before it was listening too.
  new PerformanceObserver((list) => {
    for (const entry of list.getEntries()) {
      const id = requestIdOf(entry)
      if (id && new URL(entry.name).pathname.startsWith('/api/')) store.note(id, entry.name)
    }
  }).observe({ type: 'resource', buffered: true })

  const place = document.createElement('div')
  document.body.append(place)
  createRoot(place).render(<Toolbar store={store} />)
}
