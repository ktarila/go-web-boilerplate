import type { LucideIcon } from 'lucide-react'
import { cn } from '@/lib/cn'

/** An icon on a flat square: grey, unless something is wrong. */
export function Tile({
  icon: Icon,
  tone,
  size = 'md',
  className,
}: {
  icon: LucideIcon
  tone?: 'red'
  size?: 'sm' | 'md' | 'lg'
  className?: string
}) {
  return (
    <span
      aria-hidden
      className={cn(
        'flex shrink-0 items-center justify-center rounded-field',
        {
          sm: 'size-7 [&>svg]:size-3.5',
          md: 'size-9 [&>svg]:size-4.5',
          lg: 'size-11 [&>svg]:size-5.5',
        }[size],
        tone === 'red' ? 'bg-danger-soft text-danger-text' : 'bg-sunken text-fg-2',
        className,
      )}
    >
      <Icon strokeWidth={1.9} />
    </span>
  )
}
