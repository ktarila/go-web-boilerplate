import { Link } from 'react-router'
import { useApp } from '@/api/app'
import { cn } from '@/lib/cn'

/**
 * The logo (public/logo.svg) and the app's name (a setting), linking to the
 * start of the area they head. Compact keeps only the logo on a phone.
 */
export function Brand({ to, compact = false }: { to: string; compact?: boolean }) {
  const { data } = useApp()
  return (
    <Link to={to} className="flex min-h-11 min-w-0 items-center gap-2.5 rounded-field">
      <img src="/logo.svg" alt="" width={28} height={28} className="shrink-0" />
      <span
        className={cn(
          'min-w-0 truncate font-display text-base font-semibold',
          compact && 'max-sm:sr-only',
        )}
      >
        {data?.name ?? 'Home'}
      </span>
    </Link>
  )
}
