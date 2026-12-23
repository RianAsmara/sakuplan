import { useMutation, useQueryClient } from '@tanstack/react-query'
import { api } from '../api/client'
import { ApiError, statusFromError } from '../api/errors'
import { SUGGESTIONS_KEY } from './useBudgetSuggestions'

export function useDismissSuggestion() {
  const queryClient = useQueryClient()
  return useMutation<void, ApiError, string>({
    mutationFn: async (suggestionId) => {
      try {
        await api.post(`/v1/planning/suggestions/${suggestionId}/dismiss`)
      } catch (error) {
        throw new ApiError('failed_to_dismiss_suggestion', statusFromError(error))
      }
    },
    // Awaited, so the card stays disabled until the list no longer offers it.
    onSettled: () => queryClient.invalidateQueries({ queryKey: SUGGESTIONS_KEY }),
  })
}
