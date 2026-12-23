import { useMutation, useQueryClient, type InfiniteData } from '@tanstack/react-query'
import { api } from '../api/client'
import { ApiError, statusFromError } from '../api/errors'
import { replaceNotification, type Notification, type NotificationsPage } from './notificationPages'
import { NOTIFICATION_LIST_KEY } from './useNotifications'
import { UNREAD_COUNT_KEY } from './useUnreadCount'

export function useMarkNotificationRead() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: async (notificationId: string) => {
      try {
        const { data } = await api.post<Notification>(`/v1/notifications/${notificationId}/read`)
        return data
      } catch (error) {
        throw new ApiError('failed_to_mark_notification_read', statusFromError(error))
      }
    },
    onSuccess: (updated) => {
      queryClient.setQueryData<InfiniteData<NotificationsPage, unknown>>(
        NOTIFICATION_LIST_KEY,
        (data) => replaceNotification(data, updated),
      )
      void queryClient.invalidateQueries({ queryKey: UNREAD_COUNT_KEY })
    },
  })
}
