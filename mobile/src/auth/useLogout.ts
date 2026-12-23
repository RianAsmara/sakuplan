import { useMutation, useQueryClient } from '@tanstack/react-query'
import { api } from '../api/client'
import { endSession } from './endSession'
import { getRefreshToken } from './secureTokens'

export function useLogout() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: async () => {
      const refreshToken = await getRefreshToken()
      if (refreshToken) {
        try {
          await api.post('/v1/auth/logout', { refresh_token: refreshToken })
        } catch {
          // Best-effort: the session is cleared in onSettled below regardless
          // of whether the server-side revoke succeeds.
        }
      }
    },
    onSettled: () => endSession(queryClient),
  })
}
