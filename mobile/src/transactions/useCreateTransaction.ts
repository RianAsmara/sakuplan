import { useMutation, useQueryClient } from '@tanstack/react-query'
import { ApiError, statusFromError } from '../api/errors'
import { postOnce } from '../api/postOnce'
import { refreshFigures } from '../api/refreshFigures'
import { toDateOnly } from '../format/date'
import type { components } from '../api/client'

type CreateTransactionRequest = components['schemas']['CreateTransactionRequest']
type Transaction = components['schemas']['Transaction']

export function useCreateTransaction() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: async (input: CreateTransactionRequest) => {
      try {
        return await postOnce<Transaction>('/v1/transactions', input, {
          ...input,
          // The time differs on every press; the day is what the user chose.
          occurred_at: input.occurred_at ? toDateOnly(new Date(input.occurred_at)) : undefined,
        })
      } catch (error) {
        throw new ApiError('failed_to_create_transaction', statusFromError(error))
      }
    },
    onSuccess: () => refreshFigures(queryClient),
  })
}
