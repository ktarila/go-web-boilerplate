import { useEffect, useState, type ReactNode } from 'react'
import { cn } from '@/lib/cn'
import {
  grouped,
  ms,
  plural,
  queriesOf,
  total,
  tree,
  useSeen,
  type SeenStore,
  type Step,
  type Trace,
} from './traces'

/** As often as this, a query looks like one inside a loop. */
const MANY = 5

const HIDDEN = 'toolbar-hidden'

const startsHidden = (): boolean => {
  try {
    // eslint-disable-next-line no-restricted-globals -- a yes or no, not a credential
    const said = localStorage.getItem(HIDDEN)
    return said === null ? window.innerWidth < 1024 : said === '1'
  } catch {
    return false
  }
}

const rememberHidden = (hidden: boolean): void => {
  try {
    // eslint-disable-next-line no-restricted-globals
    localStorage.setItem(HIDDEN, hidden ? '1' : '0')
  } catch {
    // Storage is blocked: it starts as it does for anyone new.
  }
}

/** Above the menu that a phone has along the bottom. */
const PLACE = 'fixed z-45 max-lg:bottom-[calc(4rem+env(safe-area-inset-bottom))] lg:bottom-0'

/**
 * The Dev toolbar: a bar along the bottom of each page, in development only, like Symfony's: the requests
 * the page made and, for each, its methods, files, queries and times.
 */
export function Toolbar({ store }: { store: SeenStore }) {
  const { here, earlier, jobs } = useSeen(store)
  const [hidden, setHidden] = useState(startsHidden)
  const [open, setOpen] = useState(false)
  const [chosen, setChosen] = useState<string>()

  useEffect(() => {
    if (!open) return
    void store.refresh()
    const timer = setInterval(() => void store.refresh(), 2000) // a job has no request to follow
    const close = (e: KeyboardEvent): void => {
      if (e.key === 'Escape') setOpen(false)
    }
    window.addEventListener('keydown', close)
    return () => {
      clearInterval(timer)
      window.removeEventListener('keydown', close)
    }
  }, [open, store])

  // So that the bar covers nothing at the end of a page.
  useEffect(() => {
    document.body.style.paddingBottom = hidden ? '' : '2.25rem'
    return () => {
      document.body.style.paddingBottom = ''
    }
  }, [hidden])

  const hide = (next: boolean): void => {
    rememberHidden(next)
    setHidden(next)
    setOpen(false)
  }

  if (hidden) {
    return (
      <button
        type="button"
        onClick={() => {
          hide(false)
        }}
        className={cn(PLACE, 'left-0 h-8 bg-ink px-3 font-mono text-xs text-on-ink')}
      >
        Dev toolbar
      </button>
    )
  }

  const queries = here.flatMap(queriesOf)
  const slowest = here.reduce<Trace | undefined>((a, b) => (a && a.ms >= b.ms ? a : b), undefined)
  const failed = here.filter((t) => (t.status ?? 0) >= 400).length
  const all: Trace[] = [...here, ...earlier, ...jobs]
  const shown = all.find((t) => t.id === chosen) ?? slowest ?? all[0]
  const show = (t: Trace): void => {
    setChosen(t.id)
    setOpen(true)
  }

  return (
    <section
      aria-label="Dev toolbar"
      className={cn(PLACE, 'inset-x-0 flex flex-col font-mono text-xs text-fg')}
    >
      {open && (
        <div className="flex h-[60vh] border-t-2 border-ink bg-surface max-md:flex-col">
          <nav
            aria-label="Requests and jobs"
            className="w-80 shrink-0 overflow-y-auto border-line max-md:h-1/3 max-md:w-full max-md:border-b md:border-r"
          >
            <Group title="This page" traces={here} shown={shown} onShow={show} />
            <Group title="Pages before" traces={earlier} shown={shown} onShow={show} />
            <Group title="Jobs" traces={jobs} shown={shown} onShow={show} />
          </nav>
          {shown ? (
            <Detail key={shown.id} trace={shown} />
          ) : (
            <p className="p-4">Nothing has been asked of the server yet.</p>
          )}
        </div>
      )}
      <div className="flex h-9 items-center bg-ink text-on-ink">
        <button
          type="button"
          aria-expanded={open}
          onClick={() => {
            setOpen(!open)
          }}
          className="flex h-full min-w-0 grow items-center gap-6 px-3 max-sm:gap-4 text-left whitespace-nowrap"
        >
          <b>Dev toolbar</b>
          <span>{plural(here.length, 'request', 'requests')}</span>
          {failed > 0 && (
            <span className="bg-danger-soft px-1.5 text-danger-text">
              {failed} refused or failed
            </span>
          )}
          <span>
            {plural(queries.length, 'query', 'queries')}, {ms(total(queries))}
          </span>
          {slowest && (
            <span className="truncate max-md:hidden">
              slowest: {slowest.name}, {ms(slowest.ms)}
            </span>
          )}
        </button>
        <button
          type="button"
          onClick={() => {
            hide(true)
          }}
          className="h-full shrink-0 px-3"
        >
          Hide
        </button>
      </div>
    </section>
  )
}

function Group({
  title,
  traces,
  shown,
  onShow,
}: {
  title: string
  traces: Trace[]
  shown: Trace | undefined
  onShow: (t: Trace) => void
}) {
  if (traces.length === 0) return null
  return (
    <>
      <h2 className="bg-sunken px-3 py-1.5 font-semibold">{title}</h2>
      <ul>
        {traces.map((t) => (
          <li key={t.id}>
            <button
              type="button"
              aria-current={t.id === shown?.id}
              onClick={() => {
                onShow(t)
              }}
              className={cn(
                'block w-full border-b border-line px-3 py-1.5 text-left hover:bg-raised',
                t.id === shown?.id && 'bg-info-soft text-info-text',
              )}
            >
              <span className="block break-all">{t.name.replace('/api/v1/', '/')}</span>
              <span className="text-fg-2">
                <Outcome trace={t} /> {ms(t.ms)}, {plural(queriesOf(t).length, 'query', 'queries')}
              </span>
            </button>
          </li>
        ))}
      </ul>
    </>
  )
}

/** The status of a request, or that a job failed. */
function Outcome({ trace: t }: { trace: Trace }) {
  const bad = t.failed || (t.status ?? 0) >= 400
  const said = t.status ? String(t.status) : t.failed ? 'failed' : 'done'
  return <span className={cn(bad && 'bg-danger-soft px-1 text-danger-text')}>{said}</span>
}

function Detail({ trace: t }: { trace: Trace & { address?: string } }) {
  const [tab, setTab] = useState<'steps' | 'queries'>('steps')
  const queries = queriesOf(t)
  const tabs = [
    { key: 'steps', label: `Steps (${String(t.steps.length)})` },
    { key: 'queries', label: `Queries (${String(queries.length)})` },
  ] as const
  return (
    <div className="flex min-h-0 min-w-0 grow flex-col">
      <header className="border-b border-line px-3 pt-2">
        <p className="font-semibold break-all">
          {t.address ? `${t.name.split(' ')[0] ?? ''} ${t.address}` : t.name}
        </p>
        <p className="text-fg-2">
          <Outcome trace={t} /> in {ms(t.ms)}, {ms(total(queries))} of it in queries
          {t.requestId && `. In the log: request_id=${t.requestId}`}
        </p>
        <div className="mt-2 flex gap-4">
          {tabs.map(({ key, label }) => (
            <button
              key={key}
              type="button"
              aria-pressed={tab === key}
              onClick={() => {
                setTab(key)
              }}
              className={cn(
                'border-b-2 border-transparent pb-1.5',
                tab === key && 'border-ink font-semibold',
              )}
            >
              {label}
            </button>
          ))}
        </div>
      </header>
      <ul className="grow overflow-y-auto">
        {tab === 'steps' && tree(t.steps).map((s) => <StepRow key={s.id} step={s} of={t} />)}
        {tab === 'queries' &&
          grouped(queries).map(({ first, times, ms: took }) => (
            <li key={first.id} className="border-b border-line px-3 py-2">
              <p>
                <b>{first.name}</b> {times > 1 && `${String(times)} times, `}
                {ms(took)} {times >= MANY && <Warning>Is it in a loop?</Warning>}
              </p>
              <Place step={first} />
              <Code>{first.sql}</Code>
            </li>
          ))}
        {t.left && <li className="px-3 py-2">And {t.left} more steps, which were not kept.</li>}
      </ul>
    </div>
  )
}

/** One step, with a line for when it ran. Pressed, it shows the SQL or how it got there. */
function StepRow({ step: s, of }: { step: Step & { depth: number }; of: Trace }) {
  const [open, setOpen] = useState(false)
  const share = (n: number): string => `${String(Math.min(100, (100 * n) / (of.ms || 1)))}%`
  const more = s.sql ?? s.path
  return (
    <li className="border-b border-line">
      <button
        type="button"
        aria-expanded={more ? open : undefined}
        onClick={() => {
          setOpen(!open)
        }}
        className="block w-full px-3 py-1.5 text-left hover:bg-raised"
      >
        <span className="flex items-baseline justify-between gap-3">
          <span className="min-w-0" style={{ paddingLeft: `${String(s.depth * 1.25)}rem` }}>
            <span className="text-fg-3">{s.kind}</span> <b className="break-all">{s.name}</b>{' '}
            {s.kind === 'voter' &&
              (s.granted ? `granted ${s.asked ?? ''}` : <Warning>refused {s.asked}</Warning>)}{' '}
            {s.error && <Warning>{s.error}</Warning>} <Place step={s} />
          </span>
          <span className="shrink-0">{ms(s.ms)}</span>
        </span>
        <span className="mt-1 block h-1 bg-sunken" aria-hidden="true">
          <span
            className="block h-full min-w-0.5 bg-ink"
            style={{ marginLeft: share(s.from), width: share(Math.min(s.ms, of.ms - s.from)) }}
          />
        </span>
      </button>
      {open && more && (
        <div className="px-3 pb-2">
          <Code>{more}</Code>
        </div>
      )}
    </li>
  )
}

function Place({ step: s }: { step: Step }) {
  if (!s.file) return null
  return (
    <span className="break-all text-fg-2">
      {s.file}
      {s.line ? `:${String(s.line)}` : ''}
    </span>
  )
}

function Warning({ children }: { children: ReactNode }) {
  return <span className="bg-danger-soft px-1 text-danger-text">{children}</span>
}

function Code({ children }: { children: string | undefined }) {
  if (!children) return null
  return <pre className="mt-1 overflow-x-auto bg-raised p-2 whitespace-pre-wrap">{children}</pre>
}
