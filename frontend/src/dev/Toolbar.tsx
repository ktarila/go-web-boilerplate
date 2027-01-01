import { useEffect, useState } from 'react'
import { cn } from '@/lib/cn'
import { Detail } from './Detail'
import type { Ask } from './panels'
import { Outcome, Warning } from './parts'
import {
  filtered,
  isBad,
  loops,
  ms,
  plural,
  queriesOf,
  repeated,
  SLOW,
  total,
  useSeen,
  warningsOf,
  type Only,
  type SeenStore,
  type Trace,
} from './traces'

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
export function Toolbar({ store, ask }: { store: SeenStore; ask: Ask }) {
  const { here, earlier, jobs } = useSeen(store)
  const [hidden, setHidden] = useState(startsHidden)
  const [open, setOpen] = useState(false)
  const [chosen, setChosen] = useState<string>()
  const [text, setText] = useState('')
  const [only, setOnly] = useState<Only>('all')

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
        className={cn(PLACE, 'right-0 h-8 bg-ink px-3 font-mono text-xs text-on-ink')}
      >
        Dev toolbar
      </button>
    )
  }

  const queries = here.flatMap(queriesOf)
  const slowest = here.reduce<Trace | undefined>((a, b) => (a && a.ms >= b.ms ? a : b), undefined)
  const failed = here.filter(isBad).length
  const again = repeated(here)
  const inLoop = here.some(loops)
  const warnings = here.flatMap(warningsOf).length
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
            <div className="sticky top-0 flex gap-2 border-b border-line bg-surface p-2">
              <input
                type="search"
                aria-label="Filter the requests"
                placeholder="Route or status"
                value={text}
                onChange={(e) => {
                  setText(e.target.value)
                }}
                className="min-w-0 grow border border-line-strong bg-surface px-2 py-1"
              />
              <select
                aria-label="Which requests"
                value={only}
                onChange={(e) => {
                  setOnly(e.target.value as Only)
                }}
                className="border border-line-strong bg-surface px-1"
              >
                <option value="all">All</option>
                <option value="slow">Slow, from {SLOW} ms</option>
                <option value="failed">Refused or failed</option>
              </select>
            </div>
            {again.map(({ name, times }) => (
              <p key={name} className="border-b border-line px-3 py-2 break-all">
                <Warning>N+1?</Warning> {name} was asked {times} times. Ask for all of them at once.
              </p>
            ))}
            <Group
              title="This page"
              traces={filtered(here, text, only)}
              shown={shown}
              onShow={show}
            />
            <Group
              title="Pages before"
              traces={filtered(earlier, text, only)}
              shown={shown}
              onShow={show}
            />
            <Group title="Jobs" traces={filtered(jobs, text, only)} shown={shown} onShow={show} />
          </nav>
          {shown ? (
            <Detail
              key={shown.id}
              trace={shown}
              jobs={jobs}
              starter={all.find((t) => t.started.some((s) => s.id === shown.jobId))}
              ask={ask}
              onShow={show}
            />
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
          className="flex h-full min-w-0 grow items-center gap-6 overflow-hidden px-3 max-sm:gap-4 text-left whitespace-nowrap"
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
          {(again.length > 0 || inLoop) && (
            <span className="bg-danger-soft px-1.5 text-danger-text">N+1?</span>
          )}
          {warnings > 0 && (
            <span className="bg-danger-soft px-1.5 text-danger-text">
              {plural(warnings, 'warning', 'warnings')}
            </span>
          )}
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
                <Outcome trace={t} /> {ms(t.ms)}, {plural(queriesOf(t).length, 'query', 'queries')}{' '}
                {loops(t) && <Warning>N+1?</Warning>}{' '}
                {warningsOf(t).length > 0 && (
                  <Warning>{plural(warningsOf(t).length, 'warning', 'warnings')}</Warning>
                )}
              </span>
            </button>
          </li>
        ))}
      </ul>
    </>
  )
}
