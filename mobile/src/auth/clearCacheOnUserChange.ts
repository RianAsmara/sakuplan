import type { QueryClient } from '@tanstack/react-query'
import { useAuthStore } from './store'

/**
 * Drops every cached query when the signed-in user leaves or changes, whatever
 * ended the session. An expired session never goes through endSession, and the
 * next account must not see the previous one's data.
 */
export function clearCacheOnUserChange(queryClient: QueryClient): () => void {
  return useAuthStore.subscribe((state, previous) => {
    if (previous.user && previous.user.id !== state.user?.id) queryClient.clear()
  })
}
