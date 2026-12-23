import { useMutation, useQueryClient } from '@tanstack/react-query'
import { api } from '../api/client'
import { ApiError, statusFromError } from '../api/errors'

export function useRevokeSession() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: async (sessionId: string) => {
      try {
        await api.delete(`/v1/sessions/${sessionId}`)
      } catch (error) {
        const status = statusFromError(error)
        // Already revoked elsewhere: the outcome the user asked for.
        if (status === 404) return
        throw new ApiError('failed_to_revoke_session', status)
      }
    },
    onSettled: () => queryClient.invalidateQueries({ queryKey: ['sessions'] }),
  })
}
