import type { ReactElement } from 'react'
import { Tooltip } from '@base-ui/react/tooltip'
import type { LucideIcon } from 'lucide-react'
import { Link } from 'react-router'
import { cn } from '@/lib/cn'
import { ICON, type Tone } from '@/lib/tone'

/** The icons at the end of a row. */
export function Actions({ always, children }: { always: boolean; children: React.ReactNode }) {
  return (
    <Tooltip.Provider delay={150}>
      {/* Out of sight until the row has the pointer or focus, where there is a pointer. */}
      <div
        className={cn(
          'flex gap-0.5 transition-opacity duration-150 @max-xl:justify-around @xl:justify-end',
          !always && '@4xl:[@media(hover:hover)]:not-group-hover:not-group-focus-within:opacity-0',
        )}
      >
        {children}
      </div>
    </Tooltip.Provider>
  )
}

/**
 * Something to do to a row: an icon that says what it is on hover or focus.
 * `on` is the row, so that someone who cannot see it knows which one.
 */
export function Action({
  icon: Icon,
  label,
  on,
  tone,
  disabled,
  expanded,
  to,
  onClick,
}: {
  icon: LucideIcon
  label: string
  on: string
  tone: Tone
  disabled?: boolean
  /** For one that opens something beneath the row: whether it is open. */
  expanded?: boolean
} & ({ to: string; onClick?: never } | { to?: never; onClick: () => void })) {
  const name = `${label} ${on}`
  const trigger: ReactElement = to ? (
    <Link to={to} aria-label={name} />
  ) : (
    <button
      type="button"
      aria-label={name}
      aria-expanded={expanded}
      disabled={disabled}
      onClick={onClick}
    />
  )
  return (
    <Tooltip.Root>
      <Tooltip.Trigger
        render={trigger}
        className={cn(
          'flex size-11 items-center justify-center rounded-field transition-colors disabled:opacity-50 sm:size-8',
          'hover:bg-line',
          ICON[tone],
        )}
      >
        <Icon className="size-4" strokeWidth={2} aria-hidden />
      </Tooltip.Trigger>
      <Tooltip.Portal>
        <Tooltip.Positioner sideOffset={6} className="z-50">
          <Tooltip.Popup className="rounded-field bg-ink px-2.5 py-1.5 text-xs font-medium text-on-ink">
            {label}
          </Tooltip.Popup>
        </Tooltip.Positioner>
      </Tooltip.Portal>
    </Tooltip.Root>
  )
}
