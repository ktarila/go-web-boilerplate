import { Can } from '@/auth/can'
import { useMe } from '@/auth/me'
import { PageHeader } from '@/components/ui/PageHeader'
import { AdminToday } from '@/features/admin/AdminToday'
import { TicketsToday } from '@/features/tickets/TicketsToday'
import { greeting, today } from '@/lib/date'

/** The first page after signing in. Each part shows only to those it is for. */
export function TodayPage() {
  const me = useMe()
  return (
    <div className="flex flex-col gap-4">
      <PageHeader title={`${greeting()}, ${me.name.split(' ')[0] ?? ''}`} description={today()} />
      <Can op="countTickets">
        <TicketsToday />
      </Can>
      <Can op="getOverview">
        <AdminToday />
      </Can>
    </div>
  )
}
