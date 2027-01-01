import { useEffect, useState } from 'react'
import { Answer, Code, Outcome, Place, Warning } from './parts'
import { asText } from './text'
import {
  called,
  isBad,
  ms,
  plural,
  type Body,
  type Change,
  type Exchange,
  type Line,
  type Plan,
  type Step,
  type Trace,
} from './traces'

/** What the panels ask the server for once they are opened, as most never are. */
export interface Ask {
  exchange: (trace: string) => Promise<Exchange>
  explain: (trace: string, step: string) => Promise<Plan>
}

const wrong = (error: unknown): string =>
  error instanceof Error ? error.message : 'The server did not answer.'

/** How Postgres does a query, and whether an index helps it. */
export function Explain({ trace, step, ask }: { trace: string; step: Step; ask: Ask }) {
  const [plan, setPlan] = useState<Plan>()
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const explain = async (): Promise<void> => {
    setBusy(true)
    setError('')
    try {
      setPlan(await ask.explain(trace, step.id))
    } catch (e) {
      setError(wrong(e))
    }
    setBusy(false)
  }
  return (
    <div className="mt-1">
      <button
        type="button"
        disabled={busy}
        onClick={() => void explain()}
        className="border border-line-strong px-2 py-0.5 hover:bg-raised"
      >
        {busy ? 'Asking Postgres…' : plan ? 'Explain again' : 'Explain'}
      </button>
      {error && (
        <p role="alert" className="mt-1">
          <Warning>{error}</Warning>
        </p>
      )}
      {plan && (
        <div className="mt-1">
          {plan.advice.map((a) => (
            <p key={a.table} className="break-words">
              {a.bad && <Warning>No index</Warning>} <b>{a.table}</b>: {a.says}
            </p>
          ))}
          {plan.advice.length === 0 && <p>It reads no table from end to end.</p>}
          {!plan.ran && (
            <p className="text-fg-2">It writes, so it was not run again. The times are guesses.</p>
          )}
          <Code>{plan.text}</Code>
        </div>
      )}
    </div>
  )
}

/** The values of a query by their numbers, how many rows it had, and how Postgres does it. */
export const AboutQuery = (about: { trace: string; step: Step; ask: Ask }) => (
  <>
    <Code>{about.step.values?.map((v, i) => `$${String(i + 1)} = ${v}`).join('\n')}</Code>
    <p className="text-fg-2">{plural(about.step.rows, 'row', 'rows')}</p>
    <Explain {...about} />
  </>
)

/** One step, with a line for when it ran. Pressed, it shows the SQL or how it got there. */
export function StepRow({
  step: s,
  of,
  ask,
}: {
  step: Step & { depth: number }
  of: Trace
  ask: Ask
}) {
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
            {called(s)} {s.error && <Warning>{s.error}</Warning>} <Place step={s} />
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
          {s.sql && <AboutQuery trace={of.id} step={s} ask={ask} />}
        </div>
      )}
    </li>
  )
}

/** What was checked before the request could do its work: the route's roles, then each voter. */
export function Security({ trace: t, votes }: { trace: Trace; votes: Step[] }) {
  const g = t.gate
  return (
    <>
      {g && (
        <li className="border-b border-line px-3 py-2">
          <p>
            <Answer yes={g.allowed} /> <b>the route</b> needs {g.needs}
          </p>
          <p className="break-words text-fg-2">
            Called by {g.who}
            {g.holds && g.holds.length > 0 && `, with the roles ${g.holds.join(', ')}`}
          </p>
        </li>
      )}
      {votes.map((s) => (
        <li key={s.id} className="border-b border-line px-3 py-2">
          <p className="break-words">
            <Answer yes={s.granted} /> <b>{s.asked}</b> on {s.record}, by {s.name}
          </p>
          <Place step={s} />
          {s.reason && <p>{s.reason}</p>}
        </li>
      ))}
      {t.offers.map((o) => (
        <li key={o.voter + o.action + o.record} className="border-b border-line px-3 py-2">
          <p className="break-words">
            <span className="text-fg-3">Button</span> <b>{o.action}</b> on {o.record}, by {o.voter}:{' '}
            {o.yes} yes, {o.no} no
          </p>
          <Place step={o} />
          {Object.entries(o.reasons).map(([reason, times]) => (
            <p key={reason}>
              {reason} {times > 1 && <span className="text-fg-2">{times} times</span>}
            </p>
          ))}
        </li>
      ))}
      {votes.length === 0 && t.offers.length === 0 && (
        <li className="px-3 py-2">
          No voter was asked{g && ', so only the route decided who may do this'}.
        </li>
      )}
    </>
  )
}

/** The rows it wrote, each column as it was and as it is, from the audit log. */
export function Changes({ trace: t }: { trace: Trace }) {
  if (t.changes.length === 0) {
    return <li className="px-3 py-2">It changed nothing that the audit log keeps.</li>
  }
  return (
    <>
      {t.changes.map((c, i) => (
        <li key={i} className="border-b border-line px-3 py-2">
          <p className="break-all">
            <span className="text-fg-3">{c.action}</span> <b>{c.table}</b> {c.id}
          </p>
          <ul className="mt-1">
            {columnsOf(c).map(({ name, before, after }) => (
              <li key={name} className="break-words">
                {name}: {before !== undefined && <del className="text-fg-2">{before}</del>} {after}
              </li>
            ))}
          </ul>
        </li>
      ))}
    </>
  )
}

const said = (v: unknown): string => (typeof v === 'string' ? v : JSON.stringify(v))

/** Each column of a change. One that was created has nothing before, and a deleted one nothing after. */
export const columnsOf = (
  c: Change,
): {
  name: string
  before: string | undefined
  after: string | undefined
}[] =>
  Object.entries(c.changes ?? {}).map(([name, [before, after]]) => ({
    name,
    before: before === null || before === undefined ? undefined : said(before),
    after: after === null || after === undefined ? undefined : said(after),
  }))

/** What was sent and answered. It is asked for only here, as an answer may be long. */
export function Exchanged({ trace: t, ask }: { trace: Trace; ask: Ask }) {
  const [exchange, setExchange] = useState<Exchange>()
  const [error, setError] = useState('')
  useEffect(() => {
    let gone = false
    ask.exchange(t.id).then(
      (e) => {
        if (!gone) setExchange(e)
      },
      (e: unknown) => {
        if (!gone) setError(wrong(e))
      },
    )
    return () => {
      gone = true
    }
  }, [t.id, ask])
  if (error) return <li className="px-3 py-2">{error}</li>
  if (!exchange) return <li className="px-3 py-2">Asking the server…</li>
  return (
    <>
      <li className="border-b border-line px-3 py-2">
        <p className="break-all">
          <b>{exchange.method}</b> {exchange.path}
        </p>
        <Code>{exchange.query.map((f) => `${f.name}=${f.value}`).join('\n')}</Code>
      </li>
      <BodyRow title="Sent" body={exchange.sent} />
      <BodyRow title="Answered" body={exchange.answered} />
    </>
  )
}

const BodyRow = ({ title, body: b }: { title: string; body: Body }) => (
  <li className="border-b border-line px-3 py-2">
    <p>
      <b>{title}</b> {b.size === 0 ? 'nothing' : `${bytes(b.size)} of ${b.type || 'no type'}`}
      {b.size > 0 && !b.text && ', which is not shown'}
    </p>
    <Code>{b.text}</Code>
  </li>
)

export const bytes = (n: number): string => {
  if (n < 1024) return `${String(n)} bytes`
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`
  return `${(n / 1024 / 1024).toFixed(1)} MB`
}

/** The jobs and emails it queued, each with the tries that have run since. */
export function Started({
  trace: t,
  jobs,
  onShow,
}: {
  trace: Trace
  jobs: Trace[]
  onShow: (t: Trace) => void
}) {
  if (t.started.length === 0) return <li className="px-3 py-2">It started no job and no email.</li>
  return (
    <>
      {isBad(t) && (
        <li className="border-b border-line px-3 py-2">
          <Warning>It failed</Warning>, so what it queued may have been undone.
        </li>
      )}
      {t.started.map(({ kind, id }) => {
        const tries = jobs.filter((j) => j.jobId === id).sort((a, b) => (a.try ?? 0) - (b.try ?? 0))
        return (
          <li key={id} className="border-b border-line px-3 py-2">
            <p className="break-all">
              <b>{kind}</b> <span className="text-fg-2">{id}</span>
            </p>
            {tries.map((j) => (
              <button
                key={j.id}
                type="button"
                onClick={() => {
                  onShow(j)
                }}
                className="block underline"
              >
                Try {j.try}: <Outcome trace={j} /> in {ms(j.ms)}
              </button>
            ))}
            {tries.length === 0 && <p>It has not run yet, or was not kept.</p>}
          </li>
        )
      })}
    </>
  )
}

/** Who was told what, in the app and by email. */
export function Notifications({ trace: t }: { trace: Trace }) {
  if (t.told.length === 0) return <li className="px-3 py-2">Nobody was told anything.</li>
  return (
    <>
      {isBad(t) && (
        <li className="border-b border-line px-3 py-2">
          <Warning>It failed</Warning>, so what it was about to send may have been undone.
        </li>
      )}
      {t.told.map((told, i) => (
        <li key={i} className="border-b border-line px-3 py-2">
          <p className="break-words">
            <span className="text-fg-3">{told.by === 'app' ? 'In the app' : 'Email'}</span>{' '}
            <b>{told.title}</b> {told.link && <span className="text-fg-2">{told.link}</span>}
          </p>
          <p>To {plural(told.to.length, 'person', 'people')}</p>
          <Code>{told.to.join('\n')}</Code>
          {told.note && <p className="text-fg-2">{told.note}</p>}
        </li>
      ))}
    </>
  )
}

/** One line of the log: what it says, then its fields, and where it was written. */
export function LogRow({ line: l }: { line: Line }) {
  const wrong = /^(WARN|ERROR)/.test(l.level)
  return (
    <li className="border-b border-line px-3 py-2">
      <p className="flex items-baseline justify-between gap-3">
        <span className="min-w-0 break-words">
          {wrong ? <Warning>{l.level}</Warning> : <span className="text-fg-3">{l.level}</span>}{' '}
          <b>{l.message}</b> <Place step={l} />
        </span>
        <span className="shrink-0">at {ms(l.from)}</span>
      </p>
      <Code>{l.fields?.map((f) => `${f.name}=${f.value}`).join('\n')}</Code>
    </li>
  )
}

/** Copies all that it did as text, for Claude or a bug report. */
export function CopyButton({ trace: t, ask }: { trace: Trace; ask: Ask }) {
  const [said, setSaid] = useState('Copy for Claude')
  const copy = async (): Promise<void> => {
    // Without what was sent, if the server has started again since.
    const exchange =
      t.kind === 'request' ? await ask.exchange(t.id).catch(() => undefined) : undefined
    try {
      await navigator.clipboard.writeText(asText(t, exchange))
      setSaid('Copied')
    } catch {
      setSaid('The browser did not let it copy')
    }
  }
  return (
    <button
      type="button"
      onClick={() => void copy()}
      className="mt-1 border border-line-strong px-2 py-0.5 hover:bg-raised"
    >
      {said}
    </button>
  )
}
