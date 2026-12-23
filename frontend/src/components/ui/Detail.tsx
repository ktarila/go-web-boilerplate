import type { ReactNode } from 'react'
import type { LucideIcon } from 'lucide-react'
import { Tile } from './Tile'

/** One fact about something: what it is, under what kind of thing that is. */
export function Detail({
  icon,
  label,
  children,
}: {
  icon: LucideIcon
  label: string
  children: ReactNode
}) {
  return (
    <div className="flex min-w-0 items-center gap-3">
      <Tile icon={icon} />
      <dl className="flex min-w-0 flex-col-reverse">
        <dt className="text-xs text-fg-3">{label}</dt>
        <dd className="font-medium wrap-anywhere">{children}</dd>
      </dl>
    </div>
  )
}
