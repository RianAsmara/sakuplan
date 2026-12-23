import { useMutation, useQueryClient } from '@tanstack/react-query'
import { api } from '../api/client'
import { ApiError, statusFromError } from '../api/errors'
import { applyBudgetChange } from '../budgets/applyBudgetChange'
import { SUGGESTIONS_KEY } from './useBudgetSuggestions'
import type { components } from '../api/client'

type Budget = components['schemas']['Budget']

export function useApplySuggestion() {
  const queryClient = useQueryClient()
  return useMutation<Budget, ApiError, string>({
    mutationFn: async (suggestionId) => {
      try {
        const { data } = await api.post<Budget>(`/v1/planning/suggestions/${suggestionId}/apply`)
        return data
      } catch (error) {
        throw new ApiError('failed_to_apply_suggestion', statusFromError(error))
      }
    },
    // Both are awaited, so the card stays disabled until the list is up to date.
    onSuccess: (budget) => applyBudgetChange(queryClient, budget),
    // The usual failure is a conflict, which means the list is stale.
    onError: () => queryClient.invalidateQueries({ queryKey: SUGGESTIONS_KEY }),
  })
}
