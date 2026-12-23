import type { ReactNode } from 'react'
import { CircleCheck, Clock, TriangleAlert } from 'lucide-react'
import { cn } from '@/lib/cn'

/** Good or bad news, or something to know, read out as it appears. */
const TONE = {
  success: [CircleCheck, 'bg-ok-soft text-ok-text'],
  error: [TriangleAlert, 'bg-danger-soft text-danger-text'],
  notice: [Clock, 'bg-warn-soft text-warn-text'],
} as const

export function Alert({ tone, children }: { tone: keyof typeof TONE; children: ReactNode }) {
  const [Icon, colours] = TONE[tone]
  return (
    <div
      role={tone === 'error' ? 'alert' : 'status'}
      className={cn(
        'flex items-start gap-3 rounded-field border-l-4 border-current px-3 py-2.5 text-sm font-medium',
        colours,
      )}
    >
      <Icon className="mt-0.5 size-4 shrink-0" aria-hidden />
      <div>{children}</div>
    </div>
  )
}
