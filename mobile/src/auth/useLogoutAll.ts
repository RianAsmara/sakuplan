import { useMutation, useQueryClient } from '@tanstack/react-query'
import { api } from '../api/client'
import { endSession } from './endSession'

export function useLogoutAll() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: async () => {
      try {
        await api.post('/v1/auth/logout-all')
      } catch {
        // Best-effort: the session is cleared in onSettled below regardless
        // of whether the server-side revoke succeeds.
      }
    },
    onSettled: () => endSession(queryClient),
  })
}
