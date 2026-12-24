import { useMutation, useQueryClient } from '@tanstack/react-query'
import { ApiError, errorBody, statusFromError } from './errors'
import { refreshFigures } from './refreshFigures'

/**
 * Saves something that moves no money. These endpoints have no idempotency key, so
 * the lists are refetched after a failure too: if the answer got lost but the
 * change was saved, it must show up instead of being entered twice.
 */
export function useSave<TResult, TInput>(send: (input: TInput) => Promise<{ data: TResult }>) {
  const queryClient = useQueryClient()
  return useMutation<TResult, ApiError, TInput>({
    mutationFn: async (input) => {
      try {
        return (await send(input)).data
      } catch (error) {
        throw new ApiError('failed_to_save', statusFromError(error), errorBody(error))
      }
    },
    onSuccess: () => refreshFigures(queryClient),
    onError: () => void refreshFigures(queryClient),
  })
}
