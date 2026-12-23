import { useQuery } from '@tanstack/react-query'
import { api } from '../api/client'
import type { components } from '../api/client'

export type NotificationPreferences = components['schemas']['NotificationPreferences']

export const NOTIFICATION_PREFERENCES_KEY = ['notification-preferences']

export function useNotificationPreferences() {
  return useQuery({
    queryKey: NOTIFICATION_PREFERENCES_KEY,
    queryFn: async () => {
      try {
        const { data } = await api.get<NotificationPreferences>('/v1/notification-preferences')
        return data
      } catch {
        throw new Error('failed_to_load_notification_preferences')
      }
    },
  })
}
