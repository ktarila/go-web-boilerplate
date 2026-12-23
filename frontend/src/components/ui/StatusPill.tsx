import type { ReactNode } from 'react'
import { Check, Clock, Info, TriangleAlert, type LucideIcon } from 'lucide-react'
import { cn } from '@/lib/cn'

const TONE = {
  done: { className: 'bg-ok-soft text-ok-text', icon: Check },
  waiting: { className: 'bg-warn-soft text-warn-text', icon: Clock },
  problem: { className: 'bg-danger-soft text-danger-text', icon: TriangleAlert },
  info: { className: 'bg-info-soft text-info-text', icon: Info },
  neutral: { className: 'bg-sunken text-fg-2', icon: null },
} satisfies Record<string, { className: string; icon: LucideIcon | null }>

export type StatusTone = keyof typeof TONE

/** A status: always words, with an icon, never colour alone. */
export function StatusPill({ tone, children }: { tone: StatusTone; children: ReactNode }) {
  const { className, icon: Icon } = TONE[tone]
  return (
    <span
      className={cn(
        'inline-flex h-6 items-center gap-1.5 rounded-field px-2 text-xs font-semibold whitespace-nowrap',
        className,
      )}
    >
      {Icon && <Icon className="size-3" strokeWidth={2.6} aria-hidden />}
      {children}
    </span>
  )
}
