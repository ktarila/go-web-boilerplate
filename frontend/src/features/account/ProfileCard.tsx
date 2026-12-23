import type { ReactNode } from 'react'
import { Avatar } from '@/components/ui/Avatar'
import { RoleBadge } from '@/components/ui/RoleBadge'

/** Who someone is, at a glance. */
export function ProfileCard({
  name,
  email,
  roles,
  status,
  actions,
  children,
  isTitle,
}: {
  name: string
  email: string
  roles: string[]
  status?: ReactNode
  actions?: ReactNode
  /** Details, in a row along the bottom. */
  children?: ReactNode
  /** The page is about them, so their name is its title. */
  isTitle?: boolean
}) {
  const Name = isTitle ? 'h1' : 'p'
  return (
    <section className="overflow-hidden rounded-card bg-surface">
      <div className="flex flex-wrap items-center gap-x-5 gap-y-4 p-4 sm:p-5">
        <Avatar name={name} className="size-16 text-xl" />
        <div className="min-w-0 flex-1 basis-56">
          <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
            <Name className="font-display text-xl font-semibold wrap-anywhere">{name}</Name>
            {status}
          </div>
          <a
            href={`mailto:${email}`}
            className="text-fg-2 wrap-anywhere hover:text-accent-text hover:underline"
          >
            {email}
          </a>
          <div className="mt-2 flex flex-wrap gap-1.5">
            {roles.length > 0 ? (
              roles.map((r) => <RoleBadge key={r} role={r} />)
            ) : (
              <span className="text-[13px] text-fg-3">No roles: can sign in, and no more.</span>
            )}
          </div>
        </div>
        {actions && (
          <div className="flex flex-wrap gap-2 max-sm:w-full max-sm:*:w-full">{actions}</div>
        )}
      </div>
      {children && (
        <div className="grid gap-4 border-t border-line bg-raised px-4 py-4 sm:grid-cols-3 sm:px-5">
          {children}
        </div>
      )}
    </section>
  )
}
