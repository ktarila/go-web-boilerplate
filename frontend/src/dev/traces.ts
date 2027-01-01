import { useSyncExternalStore } from 'react'

/** One thing that a request did, as internal/tracing/recent.go sends it. */
export interface Step {
  id: string
  within?: string
  kind: 'handler' | 'action' | 'voter' | 'query' | 'call' | 'job'
  name: string
  file?: string
  line?: number
  from: number
  ms: number
  error?: string
  path?: string
  sql?: string
  asked?: string
  record?: string
  granted?: boolean
  reason?: string
}

/** How a route decided whether to let its caller in. */
export interface Gate {
  needs: string
  who: string
  holds: string[] | null
  allowed: boolean
}

/** One thing that people were told, in the app or by email. */
export interface Told {
  by: 'app' | 'email'
  title: string
  link?: string
  to: string[]
  note?: string
}

/** One line of the log. */
export interface Line {
  from: number
  level: string
  message: string
  fields?: { name: string; value: string }[]
  file?: string
  line?: number
}

/** What one request or job did. */
export interface Trace {
  id: string
  requestId?: string
  kind: 'request' | 'job' | 'command'
  name: string
  at: string
  ms: number
  status?: number
  failed: boolean
  steps: Step[]
  logs: Line[]
  gate?: Gate
  told: Told[]
  left?: number
}

/** A request that this tab made: the page it was made from, and the address it asked for. */
interface Asked {
  page: string
  address: string
}

export interface Seen {
  page: string
  /** The newest first. Those of this page, and those this tab made before it. */
  here: (Trace & Asked)[]
  earlier: (Trace & Asked)[]
  jobs: Trace[]
}

const MOST = 200

/** A Server-Timing header says which request it was, and the browser keeps that for each. */
export const requestIdOf = (entry: PerformanceEntry): string | undefined =>
  (entry as PerformanceResourceTiming).serverTiming.find((t) => t.name === 'trace')?.description

/** The store behind the toolbar: what this tab asked for, and what the server says it did. */
export const createSeen = (load: () => Promise<Trace[]>) => {
  const asked = new Map<string, Asked>()
  const traces = new Map<string, Trace>()
  const listeners = new Set<() => void>()
  let timer: ReturnType<typeof setTimeout> | undefined
  let now: Seen = { page: '', here: [], earlier: [], jobs: [] }

  const change = (): void => {
    const page = window.location.pathname
    const mine = [...traces.values()]
      .sort((a, b) => b.at.localeCompare(a.at))
      .flatMap((t) => {
        const a = asked.get(t.requestId ?? '')
        return a ? [{ ...t, ...a }] : []
      })
    const left = mine.findIndex((t) => t.page !== page)
    now = {
      page,
      here: left < 0 ? mine : mine.slice(0, left),
      earlier: left < 0 ? [] : mine.slice(left),
      jobs: [...traces.values()]
        .filter((t) => t.kind === 'job')
        .sort((a, b) => b.at.localeCompare(a.at)),
    }
    for (const listener of listeners) listener()
  }

  const refresh = async (): Promise<void> => {
    let list: Trace[]
    try {
      list = await load()
    } catch {
      return // the server is starting again, after a change to its code
    }
    for (const t of list) traces.set(t.id, t)
    const old = [...traces.values()].sort((a, b) => b.at.localeCompare(a.at)).slice(MOST)
    for (const t of old) traces.delete(t.id)
    change()
  }

  return {
    refresh,
    /** Notes a request that is over, and soon asks what it did. */
    note: (requestId: string, url: string): void => {
      const { pathname, search } = new URL(url, window.location.origin)
      asked.set(requestId, { page: window.location.pathname, address: pathname + search })
      clearTimeout(timer)
      timer = setTimeout(() => void refresh(), 150)
    },
    subscribe: (listener: () => void) => {
      listeners.add(listener)
      return () => listeners.delete(listener)
    },
    get: (): Seen => now,
  }
}

export type SeenStore = ReturnType<typeof createSeen>

export const useSeen = (store: SeenStore): Seen => useSyncExternalStore(store.subscribe, store.get)

export const queriesOf = (t: Trace): Step[] => t.steps.filter((s) => s.kind === 'query')

/** As often as this, a query or a request looks like one for each row of a list. */
export const MANY = 5

/** Whether a query ran often enough to be in a loop. */
export const loops = (t: Trace): boolean => grouped(queriesOf(t)).some((g) => g.times >= MANY)

/** The routes that a page asked about many different things, such as each person in a list. */
export const repeated = (here: Seen['here']): { name: string; times: number }[] => {
  const by = new Map<string, Set<string>>()
  for (const t of here) by.set(t.name, (by.get(t.name) ?? new Set()).add(t.address))
  return [...by]
    .filter(([name, addresses]) => name.includes('{') && addresses.size >= MANY)
    .map(([name, addresses]) => ({ name, times: addresses.size }))
}

/** The lines that say something is wrong. */
export const warningsOf = (t: Trace): Line[] => t.logs.filter((l) => /^(WARN|ERROR)/.test(l.level))

export const total = (steps: Step[]): number => steps.reduce((sum, s) => sum + s.ms, 0)

export const ms = (n: number): string => `${n < 10 ? n.toFixed(1) : String(Math.round(n))} ms`

export const plural = (n: number, one: string, many: string): string =>
  `${String(n)} ${n === 1 ? one : many}`

/** Steps in the order of a tree, each with how deep it is. */
export const tree = (steps: Step[]): (Step & { depth: number })[] => {
  const known = new Set(steps.map((s) => s.id))
  const out: (Step & { depth: number })[] = []
  const add = (within: string | undefined, depth: number): void => {
    for (const s of steps) {
      const parent = s.within && known.has(s.within) ? s.within : undefined
      if (parent !== within) continue
      out.push({ ...s, depth })
      add(s.id, depth + 1)
    }
  }
  add(undefined, 0)
  return out
}

/** The queries by name and place, with how often each ran, the most often first. */
export const grouped = (queries: Step[]): { first: Step; times: number; ms: number }[] => {
  const by = new Map<string, Step[]>()
  for (const q of queries) by.set(q.name, [...(by.get(q.name) ?? []), q])
  return [...by.values()]
    .flatMap((all) => (all[0] ? [{ first: all[0], times: all.length, ms: total(all) }] : []))
    .sort((a, b) => b.times - a.times || b.ms - a.ms)
}
