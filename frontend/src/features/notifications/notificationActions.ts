import { useMutation, useQueryClient } from '@tanstack/react-query'
import { api, body } from '@/api/client'

/** Whatever changes a notification changes the bell and the list alike. */
const useChange = <V>(change: (value: V) => Promise<unknown>) => {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: change,
    meta: { quiet: true },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['notifications'] }),
  })
}

/** Mark one notification read. */
export const useReadNotification = () =>
  useChange((id: string) =>
    body(api.POST('/api/v1/notifications/{id}/read', { params: { path: { id } } })),
  )

/** Mark every notification read. */
export const useReadAllNotifications = () =>
  useChange(() => body(api.POST('/api/v1/notifications/read')))

/** Mark read the notifications that lead to a page just opened. */
export const useReadNotificationsOfLink = () =>
  useChange((link: string) => body(api.POST('/api/v1/notifications/read-link', { body: { link } })))

/** Delete one notification. */
export const useDeleteNotification = () =>
  useChange((id: string) =>
    body(api.DELETE('/api/v1/notifications/{id}', { params: { path: { id } } })),
  )

/** Delete notifications: all of them, or only those already read. */
export const useClearNotifications = () =>
  useChange((onlyRead: boolean) =>
    body(api.DELETE('/api/v1/notifications', { params: { query: { read: onlyRead } } })),
  )
