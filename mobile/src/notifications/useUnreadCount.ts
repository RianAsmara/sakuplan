import { useQuery } from '@tanstack/react-query'
import { api } from '../api/client'
import type { NotificationsPage } from './notificationPages'

export const UNREAD_COUNT_KEY = ['notifications', 'unread-count']

/** The count covers the whole inbox, so the smallest possible page is enough. */
export function useUnreadCount() {
  return useQuery({
    queryKey: UNREAD_COUNT_KEY,
    queryFn: async () => {
      try {
        const { data } = await api.get<NotificationsPage>('/v1/notifications', {
          params: { limit: 1 },
        })
        return data.meta.unread_count
      } catch {
        throw new Error('failed_to_load_unread_count')
      }
    },
  })
}
