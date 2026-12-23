import { useEffect, useRef, useState } from 'react'
import { Popover } from '@base-ui/react/popover'
import { useMutation, useQuery } from '@tanstack/react-query'
import { Bell, BellOff, ListChecks, MailWarning, type LucideIcon } from 'lucide-react'
import { Link, useLocation, useNavigate } from 'react-router'
import { api, body } from '@/api/client'
import { useCan } from '@/auth/can'
import { Tile } from '@/components/ui/Tile'
import { When } from '@/components/ui/When'
import { useReadNotificationsOfLink } from './notificationActions'
import { ping } from './ping'

interface Notice {
  to: string
  icon: LucideIcon
  title: string
  detail: string
}

const count = (n: number, thing: string): string =>
  n === 1 ? `1 ${thing}` : `${String(n)} ${thing}s`

/** What needs an administrator's attention: emails and jobs that failed. */
const useAdminNotices = (): Notice[] => {
  const admin = useCan('getOverview')
  const { data } = useQuery({
    queryKey: ['overview'],
    queryFn: () => body(api.GET('/api/v1/admin/overview')),
    enabled: admin,
    meta: { quiet: true },
  })
  const failed = (of: 'emails' | 'jobs') => data?.[of].find((c) => c.name === 'failed')?.count ?? 0
  const notices: Notice[] = []
  if (failed('emails') > 0)
    notices.push({
      to: '/admin/emails?status=failed',
      icon: MailWarning,
      title: `${count(failed('emails'), 'email')} could not be sent`,
      detail: 'See what went wrong, and retry.',
    })
  if (failed('jobs') > 0)
    notices.push({
      to: '/admin/jobs?status=failed',
      icon: ListChecks,
      title: `${count(failed('jobs'), 'background job')} failed`,
      detail: 'See what went wrong, and retry.',
    })
  return notices
}

/**
 * The bell in the top bar: what the app has told the person (see the server's
 * notify module), and, for an administrator, what has failed. The server
 * announces a new notification, so it appears without a refresh.
 */
export function Notifications() {
  const admin = useAdminNotices()
  const navigate = useNavigate()
  const [open, setOpen] = useState(false)
  const inbox = useQuery({
    queryKey: ['notifications'],
    queryFn: () => body(api.GET('/api/v1/notifications')),
    meta: { quiet: true },
  })
  const read = useMutation({
    mutationFn: (id: string) =>
      body(api.POST('/api/v1/notifications/{id}/read', { params: { path: { id } } })),
    meta: { quiet: true },
  })
  const readAll = useMutation({
    mutationFn: () => body(api.POST('/api/v1/notifications/read')),
    meta: { quiet: true },
  })
  const items = inbox.data?.items ?? []
  const unread = (inbox.data?.unread ?? 0) + admin.length
  // Opening the page a notification leads to, by its link or any other way, reads it.
  const { pathname } = useLocation()
  const readLink = useReadNotificationsOfLink()
  const leadsHere = items.some((n) => !n.read && n.link.split(/[?#]/)[0] === pathname)
  useEffect(() => {
    if (leadsHere) readLink.mutate(pathname)
    // Only when the page or the notifications change, not on each mutation state.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [leadsHere, pathname])
  // A ping when a new notification arrives, not for those already waiting when the page loads.
  const seen = useRef<number | null>(null)
  const waiting = inbox.data?.unread
  useEffect(() => {
    if (waiting === undefined) return
    if (seen.current !== null && waiting > seen.current) ping()
    seen.current = waiting
  }, [waiting])
  return (
    <Popover.Root open={open} onOpenChange={setOpen}>
      <Popover.Trigger
        aria-label={unread > 0 ? `Notifications: ${String(unread)} new` : 'Notifications'}
        className="relative flex size-11 shrink-0 items-center justify-center rounded-field text-fg-2 transition-colors hover:bg-sunken hover:text-fg data-popup-open:bg-sunken"
      >
        <Bell className="size-5" aria-hidden />
        {unread > 0 && (
          <span
            aria-hidden
            className="absolute top-1 right-1 flex min-w-4.5 items-center justify-center rounded-field bg-danger px-1 text-[11px] font-semibold text-on-danger"
          >
            {unread > 99 ? '99+' : unread}
          </span>
        )}
      </Popover.Trigger>
      <Popover.Portal>
        <Popover.Positioner align="end" sideOffset={8} className="z-40">
          <Popover.Popup className="flex max-h-[80vh] w-96 max-w-[calc(100vw-2rem)] animate-rise flex-col rounded-card border border-line-strong bg-surface text-sm text-fg outline-none">
            <div className="flex items-center justify-between gap-3 border-b border-line px-4 py-3">
              <Popover.Title className="text-[15px] font-semibold">Notifications</Popover.Title>
              {(inbox.data?.unread ?? 0) > 0 && (
                <button
                  type="button"
                  className="text-[13px] font-medium text-accent-text hover:underline"
                  onClick={() => {
                    readAll.mutate()
                  }}
                >
                  Mark all as read
                </button>
              )}
            </div>
            {items.length === 0 && admin.length === 0 ? (
              <div className="flex flex-col items-center gap-1 px-6 py-8 text-center">
                <Tile icon={BellOff} size="lg" className="mb-2" />
                <p className="font-semibold">You are up to date</p>
                <p className="text-[13px] text-fg-3">Anything that needs you will appear here.</p>
              </div>
            ) : (
              <ul className="overflow-y-auto p-1.5">
                {admin.map(({ to, icon, title, detail }) => (
                  <li key={to}>
                    <Link
                      to={to}
                      onClick={() => {
                        setOpen(false)
                      }}
                      className="flex items-center gap-3 rounded-field p-2.5 hover:bg-sunken"
                    >
                      <Tile icon={icon} tone="red" />
                      <span className="min-w-0">
                        <span className="block font-semibold">{title}</span>
                        <span className="block text-[13px] text-fg-3">{detail}</span>
                      </span>
                    </Link>
                  </li>
                ))}
                {items.map((n) => (
                  <li key={n.id}>
                    <button
                      type="button"
                      onClick={() => {
                        if (!n.read) read.mutate(n.id)
                        setOpen(false)
                        if (n.link) void navigate(n.link)
                      }}
                      className="flex w-full items-start gap-3 rounded-field p-2.5 text-left hover:bg-sunken"
                    >
                      <span
                        aria-hidden
                        className={`mt-1.5 size-2.5 shrink-0 rounded-field ${n.read ? 'bg-transparent' : 'bg-accent'}`}
                      />
                      <span className="min-w-0">
                        <span className={`block ${n.read ? 'font-medium' : 'font-semibold'}`}>
                          {n.title}
                          {!n.read && <span className="sr-only"> (unread)</span>}
                        </span>
                        <span className="line-clamp-2 block text-[13px] text-fg-3">
                          {n.body.split('\n\n')[0]}
                        </span>
                        <span className="block text-xs text-fg-3">
                          <When at={n.createdAt} />
                        </span>
                      </span>
                    </button>
                  </li>
                ))}
              </ul>
            )}
          </Popover.Popup>
        </Popover.Positioner>
      </Popover.Portal>
    </Popover.Root>
  )
}
