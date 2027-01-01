import { useState } from 'react'
import { cn } from '@/lib/cn'
import {
  AboutQuery,
  Changes,
  CopyButton,
  Exchanged,
  LogRow,
  Notifications,
  Security,
  Started,
  StepRow,
  type Ask,
} from './panels'
import { Code, Outcome, Place, Warning } from './parts'
import { grouped, MANY, ms, queriesOf, total, tree, type Trace } from './traces'

type Tab = 'steps' | 'queries' | 'security' | 'changes' | 'request' | 'started' | 'told' | 'logs'

/** One request or job: a tab for each thing to know of it. */
export function Detail({
  trace: t,
  jobs,
  starter,
  ask,
  onShow,
}: {
  trace: Trace & { address?: string }
  jobs: Trace[]
  /** Of a job: what queued it, if that is still known. */
  starter: Trace | undefined
  ask: Ask
  onShow: (t: Trace) => void
}) {
  const [tab, setTab] = useState<Tab>('steps')
  const queries = queriesOf(t)
  const votes = t.steps.filter((s) => s.kind === 'voter')
  const tabs = [
    { key: 'steps', label: `Steps (${String(t.steps.length)})` },
    { key: 'queries', label: `Queries (${String(queries.length)})` },
    {
      key: 'security',
      label: `Security (${String(votes.length + t.offers.length + (t.gate ? 1 : 0))})`,
    },
    { key: 'changes', label: `Changes (${String(t.changes.length)})` },
    { key: 'request', label: 'Request' },
    { key: 'started', label: `Jobs (${String(t.started.length)})` },
    { key: 'told', label: `Notifications (${String(t.told.length)})` },
    { key: 'logs', label: `Logs (${String(t.logs.length)})` },
  ] as const
  const tabsOf = tabs.filter(({ key }) => key !== 'request' || t.kind === 'request')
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
        {starter && (
          <p>
            Started by{' '}
            <button
              type="button"
              onClick={() => {
                onShow(starter)
              }}
              className="underline"
            >
              {starter.name}
            </button>
          </p>
        )}
        <CopyButton trace={t} ask={ask} />
        <div className="mt-2 flex flex-wrap gap-x-4">
          {tabsOf.map(({ key, label }) => (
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
        {tab === 'steps' &&
          tree(t.steps).map((s) => <StepRow key={s.id} step={s} of={t} ask={ask} />)}
        {tab === 'queries' &&
          grouped(queries).map(({ first, times, ms: took }) => (
            <li key={first.id} className="border-b border-line px-3 py-2">
              <p>
                <b>{first.name}</b> {times > 1 && `${String(times)} times, `}
                {ms(took)} {times >= MANY && <Warning>Is it in a loop?</Warning>}
              </p>
              <Place step={first} />
              <Code>{first.sql}</Code>
              {times > 1 && <p className="text-fg-2">The first of them:</p>}
              <AboutQuery trace={t.id} step={first} ask={ask} />
            </li>
          ))}
        {tab === 'security' && <Security trace={t} votes={votes} />}
        {tab === 'changes' && <Changes trace={t} />}
        {tab === 'request' && <Exchanged trace={t} ask={ask} />}
        {tab === 'started' && <Started trace={t} jobs={jobs} onShow={onShow} />}
        {tab === 'told' && <Notifications trace={t} />}
        {tab === 'logs' && t.logs.map((l, i) => <LogRow key={i} line={l} />)}
        {tab === 'logs' && t.logs.length === 0 && (
          <li className="px-3 py-2">It wrote nothing to the log.</li>
        )}
        {t.left && <li className="px-3 py-2">And {t.left} more steps, which were not kept.</li>}
      </ul>
    </div>
  )
}
