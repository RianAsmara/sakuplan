import { useInfiniteQuery } from '@tanstack/react-query'
import { api } from '../api/client'
import type { NotificationsPage } from './notificationPages'

export const NOTIFICATION_LIST_KEY = ['notifications', 'list']

export function useNotifications() {
  return useInfiniteQuery({
    queryKey: NOTIFICATION_LIST_KEY,
    initialPageParam: undefined as string | undefined,
    queryFn: async ({ pageParam }) => {
      try {
        const { data } = await api.get<NotificationsPage>('/v1/notifications', {
          params: { limit: 50, cursor: pageParam },
        })
        return data
      } catch {
        throw new Error('failed_to_load_notifications')
      }
    },
    getNextPageParam: (lastPage) => lastPage.meta.next_cursor || undefined,
  })
}
