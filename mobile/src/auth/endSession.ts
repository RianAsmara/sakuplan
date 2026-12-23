import type { QueryClient } from '@tanstack/react-query'
import { clearRefreshToken } from './secureTokens'
import { useAuthStore } from './store'

/**
 * Forgets the signed-in user on this device. Clearing the access token makes
 * the (app) layout redirect to login; the cached queries go too, so the next
 * account to sign in never sees this one's data.
 */
export async function endSession(queryClient: QueryClient): Promise<void> {
  await clearRefreshToken()
  useAuthStore.getState().clearSession()
  queryClient.removeQueries()
}
