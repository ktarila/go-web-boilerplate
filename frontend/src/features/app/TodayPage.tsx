import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router'
import { api, body } from '@/api/client'
import { Can } from '@/auth/can'
import { useMe } from '@/auth/me'
import { buttonClass } from '@/components/ui/Button'
import { Card } from '@/components/ui/Card'
import { EmptyState } from '@/components/ui/EmptyState'
import { Loaded } from '@/components/ui/Loaded'
import { PageHeader } from '@/components/ui/PageHeader'
import { StatusPill } from '@/components/ui/StatusPill'
import { When } from '@/components/ui/When'
import { AdminToday } from '@/features/admin/AdminToday'
import { PLACES } from '@/features/tickets/words'
import { cn } from '@/lib/cn'
import { greeting, today } from '@/lib/date'

/** The first page after signing in. Each part shows only to those it is for. */
export function TodayPage() {
  const me = useMe()
  return (
    <div className="flex flex-col gap-4">
      <PageHeader title={`${greeting()}, ${me.name.split(' ')[0] ?? ''}`} description={today()} />
      <Can op="countTickets">
        <TicketFigures />
        <LatestTickets />
      </Can>
      <Can op="getOverview">
        <AdminToday />
      </Can>
    </div>
  )
}

const GROUND = { open: 'bg-marigold', answered: 'bg-sky', closed: 'bg-mint' } as const

/** How many tickets are in each place, as solid blocks leading to the list. */
function TicketFigures() {
  const counts = useQuery({
    queryKey: ['tickets', 'counts'],
    queryFn: () => body(api.GET('/api/v1/tickets/counts')),
  })
  return (
    <ul className="grid grid-cols-3 gap-2 sm:gap-4">
      {(['open', 'answered', 'closed'] as const).map((place) => (
        <li key={place}>
          <Link
            to={`/app/tickets?place=${place}`}
            className={cn(
              'group flex h-full flex-col rounded-card p-3 text-on-bright sm:p-5',
              GROUND[place],
            )}
          >
            <span className="font-semibold group-hover:underline">{PLACES[place].label}</span>
            <span className="mt-3 text-4xl leading-none font-semibold sm:text-[56px]">
              {counts.data?.[place] ?? '–'}
            </span>
            <span className="mt-3 text-[13px] max-sm:hidden">{PLACES[place].about}</span>
          </Link>
        </li>
      ))}
    </ul>
  )
}

function LatestTickets() {
  const latest = useQuery({
    queryKey: ['tickets', 'latest'],
    queryFn: () =>
      body(api.GET('/api/v1/tickets', { params: { query: { size: 5, sort: '-updated' } } })),
  })
  return (
    <Card
      title="Latest tickets"
      actions={
        <Link to="/app/tickets" className={buttonClass('secondary', 'sm:h-8')}>
          See all
        </Link>
      }
    >
      <Loaded query={latest}>
        {({ items }) =>
          items.length === 0 ? (
            <EmptyState title="No tickets yet" description="One appears here once it is opened." />
          ) : (
            <ul className="-my-2 divide-y divide-line">
              {items.map((t) => (
                <li key={t.id} className="flex items-center gap-4 py-3">
                  <div className="min-w-0 flex-1">
                    <Link
                      to={`/app/tickets/${t.id}`}
                      className="block truncate font-semibold hover:text-accent-text hover:underline"
                    >
                      {t.title}
                    </Link>
                    <p className="text-[13px] text-fg-3">
                      {t.author}, <When at={t.updatedAt} />
                    </p>
                  </div>
                  <StatusPill tone={PLACES[t.place].tone}>{PLACES[t.place].label}</StatusPill>
                </li>
              ))}
            </ul>
          )
        }
      </Loaded>
    </Card>
  )
}
