import type { ReactNode } from 'react'
import { ArrowLeft } from 'lucide-react'
import { Link } from 'react-router'

/** What a page is, and what can be done on it. Goes first on the page. */
export function PageHeader({
  title,
  description,
  under,
  actions,
}: {
  title: string
  description?: string
  /** The list this page is one of. */
  under?: { to: string; label: string }
  actions?: ReactNode
}) {
  return (
    <div className="flex flex-wrap items-end justify-between gap-x-6 gap-y-4">
      <div className="min-w-0">
        {under && <Back {...under} />}
        <h1 className="text-2xl leading-tight font-semibold wrap-anywhere sm:text-[28px]">
          {title}
        </h1>
        {description && <p className="mt-1 max-w-3xl text-[15px] text-fg-2">{description}</p>}
      </div>
      {actions && (
        <div className="flex flex-wrap gap-2 max-sm:w-full max-sm:*:flex-1">{actions}</div>
      )}
    </div>
  )
}

/** Back to the list a page is one of. */
export function Back({ to, label }: { to: string; label: string }) {
  return (
    <Link
      to={to}
      className="mb-2 inline-flex items-center gap-1.5 text-[13px] font-medium text-fg-2 hover:text-accent-text hover:underline"
    >
      <ArrowLeft className="size-3.5" aria-hidden />
      {label}
    </Link>
  )
}
