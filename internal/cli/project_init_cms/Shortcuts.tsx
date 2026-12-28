import { Link } from 'react-router'
import { useMe } from '@/auth/me'
import { sections } from '@/components/layout/menu'
import { Card } from '@/components/ui/Card'
import { EmptyState } from '@/components/ui/EmptyState'
import { Tile } from '@/components/ui/Tile'

/** The dashboard until it has something of its own to show: the pages this person may use. */
export function Shortcuts() {
  const pages = sections(useMe())
    .flatMap((section) => section.items)
    .filter((page) => page.to !== '/app')
  if (pages.length === 0)
    return (
      <Card>
        <EmptyState
          title="Nothing here yet"
          description="The pages you can use will appear here."
        />
      </Card>
    )
  return (
    <ul className="grid gap-2 sm:grid-cols-2 sm:gap-4 xl:grid-cols-3">
      {pages.map(({ to, label, icon }) => (
        <li key={to}>
          <Link
            to={to}
            className="flex items-center gap-3 rounded-card bg-surface p-4 font-semibold hover:text-accent-text hover:underline"
          >
            <Tile icon={icon} />
            {label}
          </Link>
        </li>
      ))}
    </ul>
  )
}
