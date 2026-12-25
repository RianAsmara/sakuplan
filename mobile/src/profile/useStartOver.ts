import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useRouter } from 'expo-router'
import { api, type components } from '../api/client'
import { ApiError, statusFromError } from '../api/errors'
import type { Proof } from '../auth/IdentityProof'
import { forgetBillPayments } from '../bills/billPaymentAttempts'
import { clearDraft } from '../onboarding/savedDraft'

export const START_OVER_CONFIRMATION = 'KOSONGKAN'

/** Erases everything the user entered, then opens the onboarding. */
export function useStartOver() {
  const queryClient = useQueryClient()
  const router = useRouter()
  return useMutation<components['schemas']['User'], ApiError, NonNullable<Proof>>({
    mutationFn: async (proof) => {
      const body: components['schemas']['StartOverRequest'] = { confirmation: START_OVER_CONFIRMATION, ...proof }
      try {
        return (await api.post<components['schemas']['User']>('/v1/me/start-over', body)).data
      } catch (error) {
        throw new ApiError('failed_to_start_over', statusFromError(error))
      }
    },
    onSuccess: async () => {
      forgetBillPayments()
      await clearDraft()
      // Nothing erased may stay on screen, not even until the new answer is in.
      await queryClient.cancelQueries()
      void queryClient.resetQueries()
      router.replace('/(app)/onboarding')
    },
  })
}
