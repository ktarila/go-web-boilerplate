import { useState } from 'react'
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { Bell, BellOff, Trash2 } from 'lucide-react'
import { useNavigate } from 'react-router'
import { api, body } from '@/api/client'
import { Button } from '@/components/ui/Button'
import { Card } from '@/components/ui/Card'
import { Loaded } from '@/components/ui/Loaded'
import { Segments } from '@/components/ui/Segments'
import { When } from '@/components/ui/When'
import {
  useClearNotifications,
  useDeleteNotification,
  useReadAllNotifications,
  useReadNotification,
} from './notificationActions'

const SIZE = 10

/** Every notification the person has had, a page at a time, to open, mark read, or delete. */
export function NotificationsCard() {
  const [which, setWhich] = useState('all')
  const [page, setPage] = useState(1)
  const [sure, setSure] = useState(false)
  const navigate = useNavigate()
  const list = useQuery({
    queryKey: ['notifications', 'page', which, page],
    queryFn: () =>
      body(
        api.GET('/api/v1/notifications/all', {
          params: { query: { page, size: SIZE, unread: which === 'unread' } },
        }),
      ),
    placeholderData: keepPreviousData,
  })
  const read = useReadNotification()
  const readAll = useReadAllNotifications()
  const remove = useDeleteNotification()
  const clear = useClearNotifications()
  return (
    <Card
      icon={Bell}
      title="Notifications"
      description="Everything the app has told you. Opening a notification's page marks it read."
      actions={
        <div className="flex flex-wrap items-center gap-2">
          <Button
            variant="outline"
            disabled={readAll.isPending}
            onClick={() => {
              readAll.mutate(undefined)
            }}
          >
            Mark all read
          </Button>
          <Button
            variant="outline"
            disabled={clear.isPending}
            onClick={() => {
              clear.mutate(true)
            }}
          >
            Delete read
          </Button>
          {sure ? (
            <Button
              variant="danger"
              disabled={clear.isPending}
              onClick={() => {
                clear.mutate(false)
                setSure(false)
                setPage(1)
              }}
            >
              Yes, delete all
            </Button>
          ) : (
            <Button
              variant="dangerOutline"
              onClick={() => {
                setSure(true)
              }}
            >
              <Trash2 className="size-4" aria-hidden />
              Delete all
            </Button>
          )}
        </div>
      }
    >
      <div className="flex flex-col gap-4">
        <Segments
          label="Show"
          value={which}
          onChange={(v) => {
            setWhich(v)
            setPage(1)
            setSure(false)
          }}
          options={[
            { value: 'all', label: 'All' },
            { value: 'unread', label: 'Unread' },
          ]}
        />
        <Loaded query={list}>
          {(data) =>
            data.items.length === 0 ? (
              <div className="flex flex-col items-center gap-1 py-8 text-center">
                <BellOff className="size-7 text-fg-3" aria-hidden />
                <p className="font-semibold">
                  {which === 'unread' ? 'Nothing unread' : 'No notifications'}
                </p>
              </div>
            ) : (
              <>
                <ul className="flex flex-col gap-2">
                  {data.items.map((n) => (
                    <li
                      key={n.id}
                      className="flex items-start gap-3 rounded-field bg-sunken/60 p-3"
                    >
                      <span
                        aria-hidden
                        className={`mt-1.5 size-2.5 shrink-0 rounded-field ${n.read ? 'bg-transparent' : 'bg-accent'}`}
                      />
                      <button
                        type="button"
                        className="min-w-0 flex-1 text-left"
                        onClick={() => {
                          if (!n.read) read.mutate(n.id)
                          if (n.link) void navigate(n.link)
                        }}
                      >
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
                      </button>
                      <button
                        type="button"
                        aria-label={`Delete: ${n.title}`}
                        className="grid size-9 shrink-0 place-items-center rounded-field text-fg-3 hover:bg-surface hover:text-danger-text"
                        onClick={() => {
                          remove.mutate(n.id)
                        }}
                      >
                        <Trash2 className="size-4" aria-hidden />
                      </button>
                    </li>
                  ))}
                </ul>
                <div className="flex items-center justify-between gap-3 text-[13px] text-fg-3">
                  <span>
                    {data.total} in all · page {data.page} of{' '}
                    {Math.max(1, Math.ceil(data.total / SIZE))}
                  </span>
                  <span className="flex gap-2">
                    <Button
                      variant="outline"
                      disabled={page <= 1}
                      onClick={() => {
                        setPage(page - 1)
                      }}
                    >
                      Newer
                    </Button>
                    <Button
                      variant="outline"
                      disabled={page * SIZE >= data.total}
                      onClick={() => {
                        setPage(page + 1)
                      }}
                    >
                      Older
                    </Button>
                  </span>
                </div>
              </>
            )
          }
        </Loaded>
      </div>
    </Card>
  )
}
