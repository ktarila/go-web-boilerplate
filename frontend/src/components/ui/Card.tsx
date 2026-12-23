import type { ReactNode } from 'react'
import type { LucideIcon } from 'lucide-react'
import { cn } from '@/lib/cn'

interface HeadProps {
  title?: string
  description?: string
  icon?: LucideIcon
  actions?: ReactNode
}

const CARD = 'min-w-0 rounded-card bg-surface'

function Head({ title, description, icon: Icon, actions }: HeadProps) {
  if (!title) return null
  return (
    <div className="flex flex-wrap items-center gap-x-4 gap-y-3 border-b border-line px-4 py-3 sm:px-5">
      {/* The words keep a readable width: buttons that would squeeze them go below. */}
      <div className="flex min-w-0 flex-[1_1_16rem] items-start gap-3">
        {Icon && <Icon className="mt-0.5 size-4.5 shrink-0 text-accent-text" aria-hidden />}
        <div className="min-w-0 flex-1">
          <h2 className="text-[15px] leading-5.5 font-semibold wrap-anywhere">{title}</h2>
          {description && <p className="text-[13px] text-fg-3">{description}</p>}
        </div>
      </div>
      {actions}
    </div>
  )
}

/** A block of the page. min-w-0 so wide contents scroll inside it, not the page. */
export function Card({
  className,
  children,
  ...head
}: HeadProps & { className?: string; children?: ReactNode }) {
  return (
    <section className={cn(CARD, className)}>
      <Head {...head} />
      {children && <div className="p-4 sm:p-5">{children}</div>}
    </section>
  )
}

/** A card holding a list, which reaches its edges, under a row of filters. */
export function ListCard({
  filters,
  children,
  ...head
}: HeadProps & { filters?: ReactNode; children: ReactNode }) {
  return (
    <section className={cn(CARD, 'overflow-clip [&>[role=alert]]:m-4')}>
      <Head {...head} />
      {filters && (
        <div className="flex flex-wrap items-center gap-2 border-b border-line px-4 py-3 max-sm:flex-col max-sm:items-stretch sm:px-5">
          {filters}
        </div>
      )}
      {children}
    </section>
  )
}
