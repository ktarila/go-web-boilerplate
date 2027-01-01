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
  /** Of a call: what was asked, such as GET ecm.example.com, and the status of its answer. */
  service?: string
  status?: number
  sql?: string
  values?: string[]
  rows: number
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

/** What a voter said each time it was asked whether to offer something, such as a button. */
export interface Offer {
  action: string
  record: string
  voter: string
  file?: string
  line?: number
  yes: number
  no: number
  reasons: Record<string, number>
}

/** A row that was written, each column with what it was and what it is. */
export interface Change {
  action: string
  table: string
  id: string
  changes: Record<string, [unknown, unknown]> | null
}

export interface Body {
  type: string
  size: number
  text: string
}

/** What a request sent, and what it was answered. */
export interface Exchange {
  method: string
  path: string
  query: { name: string; value: string }[]
  sent: Body
  answered: Body
}

/** How Postgres does a query, as internal/postgres/explain.go says. */
export interface Plan {
  text: string
  ran: boolean
  advice: { table: string; says: string; bad: boolean }[]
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
  offers: Offer[]
  changes: Change[]
  started: { kind: string; id: string }[]
  /** Of a job: its own id, and which try this was. */
  jobId?: string
  try?: number
  left?: number
}

/** A request that this tab made: the page it was made from, and the address it asked for. */
interface Asked {
  page: string
  /** When the page was loaded, as a reload starts its list again. */
  load: number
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

/** Where the tab keeps its requests, so that a reload or a new server does not lose them. */
export interface Kept {
  read: () => (Trace & Asked)[]
  write: (mine: (Trace & Asked)[]) => void
}

const MOST_KEPT = 50

/** The store behind the toolbar: what this tab asked for, and what the server says it did. */
export const createSeen = (
  load: () => Promise<Trace[]>,
  kept: Kept = { read: () => [], write: () => undefined },
  loaded = performance.timeOrigin,
) => {
  const asked = new Map<string, Asked>()
  const traces = new Map<string, Trace>()
  let written = ''
  for (const { page, load: at, address, ...t } of kept.read()) {
    traces.set(t.id, t)
    if (t.requestId) asked.set(t.requestId, { page, load: at, address })
  }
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
    const left = mine.findIndex((t) => t.page !== page || t.load !== loaded)
    now = {
      page,
      here: left < 0 ? mine : mine.slice(0, left),
      earlier: left < 0 ? [] : mine.slice(left),
      jobs: [...traces.values()]
        .filter((t) => t.kind === 'job')
        .sort((a, b) => b.at.localeCompare(a.at)),
    }
    const newest = mine.slice(0, MOST_KEPT)
    const ids = newest.map((t) => t.id).join()
    if (ids !== written) kept.write(newest)
    written = ids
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
      asked.set(requestId, {
        page: window.location.pathname,
        load: loaded,
        address: pathname + search,
      })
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

/** From this many milliseconds, a request is slow. */
export const SLOW = 200

export type Only = 'all' | 'slow' | 'failed'

/** Whether a request did badly: it was refused, or it failed. */
export const isBad = (t: Trace): boolean => t.failed || (t.status ?? 0) >= 400

/** The traces whose route, address or status has every word of the text. */
export const filtered = <T extends Trace & { address?: string }>(
  traces: T[],
  text: string,
  only: Only,
): T[] => {
  const words = text.toLowerCase().split(/\s+/)
  return traces.filter((t) => {
    if (only === 'slow' && t.ms < SLOW) return false
    if (only === 'failed' && !isBad(t)) return false
    const about = `${t.name} ${t.address ?? ''} ${String(t.status ?? '')}`.toLowerCase()
    return words.every((w) => about.includes(w))
  })
}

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

/** What a call asked and was answered. */
export const called = (s: Step): string =>
  s.service ? `${s.service}${s.status ? `, ${String(s.status)}` : ''}` : ''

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
