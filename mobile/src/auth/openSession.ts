import type { QueryClient } from '@tanstack/react-query'
import type { components } from '../api/client'
import { saveRefreshToken } from './secureTokens'
import { useAuthStore } from './store'

export async function openSession(queryClient: QueryClient, pair: components['schemas']['TokenPair']): Promise<void> {
  await saveRefreshToken(pair.refresh_token)
  useAuthStore.getState().setSession(pair.access_token, pair.user)
  // Known right away, so that a new user goes to the onboarding without seeing Beranda first.
  queryClient.setQueryData(['me'], pair.user)
}
