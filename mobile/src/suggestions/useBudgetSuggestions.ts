import { useQuery } from '@tanstack/react-query'
import { api } from '../api/client'
import type { operations } from '../api/client'

type SuggestionsResponse =
  operations['listBudgetSuggestions']['responses'][200]['content']['application/json']

export const SUGGESTIONS_KEY = ['planning', 'suggestions']

export function useBudgetSuggestions() {
  return useQuery({
    queryKey: SUGGESTIONS_KEY,
    queryFn: async () => {
      try {
        const { data } = await api.get<SuggestionsResponse>('/v1/planning/suggestions')
        return data.data
      } catch {
        throw new Error('failed_to_load_budget_suggestions')
      }
    },
  })
}
