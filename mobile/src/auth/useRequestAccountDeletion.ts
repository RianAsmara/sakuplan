import { useMutation, useQueryClient } from '@tanstack/react-query'
import { api } from '../api/client'
import { ApiError, statusFromError } from '../api/errors'
import { DELETION_CONFIRMATION } from './deletionConfirmation'
import type { Proof } from './IdentityProof'
import { endSession } from './endSession'
import type { components } from '../api/client'

type AccountDeletionRequest = components['schemas']['AccountDeletionRequest']
type AccountDeletion = components['schemas']['AccountDeletion']

export function useRequestAccountDeletion() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: async (proof: NonNullable<Proof>) => {
      const body: AccountDeletionRequest = { confirmation: DELETION_CONFIRMATION, ...proof }
      try {
        const { data } = await api.post<AccountDeletion>('/v1/me/deletion', body)
        return data
      } catch (error) {
        throw new ApiError('failed_to_request_account_deletion', statusFromError(error))
      }
    },
    // Unlike logout, only on success: after a failure the account still exists.
    onSuccess: () => endSession(queryClient),
  })
}
