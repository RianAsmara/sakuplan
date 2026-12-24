import { useMutation } from '@tanstack/react-query'
import { api } from '../api/client'
import { ApiError, statusFromError } from '../api/errors'
import type { components } from '../api/client'

type RecommendationRequest = components['schemas']['RecommendationRequest']
type Recommendation = components['schemas']['Recommendation']

export function useCreateBudgetRecommendation() {
  return useMutation({
    mutationFn: async (input: RecommendationRequest) => {
      try {
        const { data } = await api.post<Recommendation>('/v1/planning/recommendations', input)
        // Without the bills the plan would show money that is already spoken for.
        if (!Number.isSafeInteger(data.fixed_bills)) throw new Error('missing_fixed_bills')
        return data
      } catch (error) {
        throw new ApiError('failed_to_create_recommendation', statusFromError(error))
      }
    },
  })
}
