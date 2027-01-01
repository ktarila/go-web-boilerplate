import { Tooltip } from '@base-ui/react/tooltip'
import type { Schema } from '@/api/client'
import { dayOf } from '@/lib/date'
import { count } from '@/lib/number'

type Day = Schema['Day']

const SERIES = [
  { name: 'Sign-ins', colour: 'bg-cobalt dark:bg-sky' },
  { name: 'Changes and other actions', colour: 'bg-marigold' },
] as const

const PLOT = 'h-44'

/** A round number at or above the highest day, that halves into a whole one. */
const ceiling = (highest: number): number =>
  [4, 10, 20, 40, 100, 200, 400, 1000, 2000, 4000].find((n) => n >= highest) ??
  Math.ceil(highest / 10_000) * 10_000

/** How much was done on each of the last fourteen days. */
export function ActivityChart({ days }: { days: Day[] }) {
  const top = ceiling(Math.max(...days.map((d) => d.done)))
  const share = (n: number) => `${String((n / top) * 100)}%`
  return (
    <div>
      <ul className="mb-5 flex flex-wrap gap-x-5 gap-y-1 text-[13px] text-fg-2">
        {SERIES.map(({ name, colour }) => (
          <li key={name} className="flex items-center gap-2">
            <span className={`size-2.5 rounded-field ${colour}`} aria-hidden />
            {name}
          </li>
        ))}
      </ul>
      <div className="relative flex gap-3">
        <div
          aria-hidden
          className={`flex flex-col justify-between text-right text-xs text-fg-3 tabular-nums max-sm:absolute max-sm:left-0 ${PLOT}`}
        >
          {[top, top / 2, 0].map((n) => (
            <span key={n} className="-my-2 bg-surface leading-4 max-sm:pr-1">
              {count(n)}
            </span>
          ))}
        </div>
        <div className="relative min-w-0 flex-1">
          <div
            aria-hidden
            className={`absolute inset-x-0 top-0 flex flex-col justify-between ${PLOT}`}
          >
            {[0, 1, 2].map((n) => (
              <span key={n} className="h-px bg-line" />
            ))}
          </div>
          <Tooltip.Provider delay={0}>
            <div role="group" aria-label="Activity, by day" className="relative flex">
              {days.map((d, i) => (
                <Column key={d.day} day={d} share={share} named={(days.length - 1 - i) % 3 === 0} />
              ))}
            </div>
          </Tooltip.Provider>
        </div>
      </div>
    </div>
  )
}

function Column({
  day: { day, done, signIns },
  share,
  named,
}: {
  day: Day
  share: (n: number) => string
  named: boolean
}) {
  const other = done - signIns
  const values = [signIns, other]
  return (
    <Tooltip.Root>
      <Tooltip.Trigger
        aria-label={`${dayOf(day)}: ${SERIES.map((s, i) => `${s.name} ${String(values[i])}`).join(', ')}`}
        className="group flex min-w-0 flex-1 flex-col items-center rounded-field hover:bg-sunken"
      >
        <span className={`flex w-full flex-col items-center justify-end ${PLOT}`}>
          {other > 0 && (
            <span className="w-3/5 max-w-6 bg-marigold" style={{ height: share(other) }} />
          )}
          {signIns > 0 && (
            <span
              className={`w-3/5 max-w-6 bg-cobalt dark:bg-sky ${other > 0 ? 'border-t-2 border-surface' : ''}`}
              style={{ height: share(signIns) }}
            />
          )}
        </span>
        <span aria-hidden className="mt-2 h-4 text-xs whitespace-nowrap text-fg-3">
          {named && dayOf(day).split(' ').slice(0, 2).join(' ')}
        </span>
      </Tooltip.Trigger>
      <Tooltip.Portal>
        <Tooltip.Positioner sideOffset={6} className="z-50">
          <Tooltip.Popup className="rounded-field border border-line-strong bg-surface px-3 py-2 text-xs text-fg ">
            <span className="block font-semibold">{dayOf(day)}</span>
            {SERIES.map(({ name, colour }, i) => (
              <span key={name} className="mt-1 flex items-center gap-2">
                <span className={`h-0.5 w-3 ${colour}`} aria-hidden />
                <strong className="tabular-nums">{values[i]}</strong>
                <span className="text-fg-3">{name}</span>
              </span>
            ))}
          </Tooltip.Popup>
        </Tooltip.Positioner>
      </Tooltip.Portal>
    </Tooltip.Root>
  )
}
