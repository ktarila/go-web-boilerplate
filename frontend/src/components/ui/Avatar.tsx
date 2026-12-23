import { cn } from '@/lib/cn'

const GROUNDS = ['bg-marigold', 'bg-mint', 'bg-coral', 'bg-sky'] as const

/** Always the same colour for the same name. */
const groundOf = (name: string): string =>
  GROUNDS[Array.from(name, (c) => c.charCodeAt(0)).reduce((a, b) => a + b, 0) % GROUNDS.length] ??
  GROUNDS[0]

/** Someone's initials. Their name is always beside it, so it is not read out. */
export function Avatar({ name, className }: { name: string; className?: string }) {
  return (
    <span
      aria-hidden
      className={cn(
        'flex size-9 shrink-0 items-center justify-center rounded-field text-xs font-semibold text-on-bright',
        groundOf(name),
        className,
      )}
    >
      {name
        .split(' ')
        .map((part) => part.charAt(0))
        .slice(0, 2)
        .join('')
        .toUpperCase()}
    </span>
  )
}
