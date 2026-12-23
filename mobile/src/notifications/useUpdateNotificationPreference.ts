import { useMutation, useQueryClient } from '@tanstack/react-query'
import { api } from '../api/client'
import { ApiError, statusFromError } from '../api/errors'
import type { NotificationType } from './preferenceLabels'
import {
  NOTIFICATION_PREFERENCES_KEY,
  type NotificationPreferences,
} from './useNotificationPreferences'

const MUTATION_KEY = ['update-notification-preference']

/**
 * The PUT replaces all six flags, so two quick taps must not overwrite each
 * other: `scope` runs them one at a time and each sends the latest cached
 * state, which onMutate has already updated for every tap so far.
 */
export function useUpdateNotificationPreference() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationKey: MUTATION_KEY,
    scope: { id: 'notification-preferences' },
    onMutate: async ({ type, enabled }: { type: NotificationType; enabled: boolean }) => {
      await queryClient.cancelQueries({ queryKey: NOTIFICATION_PREFERENCES_KEY })
      queryClient.setQueryData<NotificationPreferences>(
        NOTIFICATION_PREFERENCES_KEY,
        (current) => current && { ...current, [type]: enabled },
      )
    },
    mutationFn: async () => {
      const preferences = queryClient.getQueryData<NotificationPreferences>(
        NOTIFICATION_PREFERENCES_KEY,
      )
      try {
        await api.put<NotificationPreferences>('/v1/notification-preferences', preferences)
      } catch (error) {
        throw new ApiError('failed_to_update_notification_preferences', statusFromError(error))
      }
    },
    // Only after the last queued tap; an earlier refetch would flip later ones back.
    onSettled: () => {
      if (queryClient.isMutating({ mutationKey: MUTATION_KEY }) === 1) {
        void queryClient.invalidateQueries({ queryKey: NOTIFICATION_PREFERENCES_KEY })
      }
    },
  })
}
