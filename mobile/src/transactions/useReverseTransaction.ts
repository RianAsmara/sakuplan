import { useMutation, useQueryClient } from '@tanstack/react-query'
import { ApiError, statusFromError } from '../api/errors'
import { postOnce } from '../api/postOnce'
import { refreshFigures } from '../api/refreshFigures'
import type { components } from '../api/client'

type Transaction = components['schemas']['Transaction']

export function useReverseTransaction() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: async ({ id, reason }: { id: string; reason: string }) => {
      try {
        return await postOnce<Transaction>(`/v1/transactions/${id}/reverse`, { reason })
      } catch (error) {
        throw new ApiError('failed_to_reverse_transaction', statusFromError(error))
      }
    },
    onSuccess: () => refreshFigures(queryClient),
  })
}
