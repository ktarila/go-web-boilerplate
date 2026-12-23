import type { ReactNode } from 'react'
import { Inbox, type LucideIcon } from 'lucide-react'
import { Tile } from './Tile'

/** Where a list would be, when there is nothing to list. */
export function EmptyState({
  title,
  description,
  action,
  icon = Inbox,
}: {
  title: string
  description?: string
  action?: ReactNode
  icon?: LucideIcon
}) {
  return (
    <div className="flex flex-col items-center gap-2 px-4 py-12 text-center">
      <Tile icon={icon} size="lg" className="mb-1" />
      <p className="text-[15px] font-semibold">{title}</p>
      {description && <p className="max-w-md text-fg-3">{description}</p>}
      {action && <div className="mt-3">{action}</div>}
    </div>
  )
}
