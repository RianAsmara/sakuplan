import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '../api/client'
import type { components } from '../api/client'
import { ApiError, errorBody, statusFromError } from '../api/errors'
import { useMoneyRequest } from '../api/useMoneyRequest'
import type { Answers } from './draft'

type User = components['schemas']['User']
export type Preview = components['schemas']['OnboardingPreview']
export type PlanPart = components['schemas']['PlanPart']

/** The plan for these answers. The API calculates it and stores nothing. */
export function useOnboardingPreview(answers: Answers) {
  return useQuery<Preview, ApiError>({
    queryKey: ['onboarding', 'preview', answers],
    queryFn: async () => {
      try {
        const { data } = await api.post<Preview>('/v1/onboarding/preview', answers)
        return data
      } catch (error) {
        throw new ApiError('failed_to_preview_plan', statusFromError(error), errorBody(error))
      }
    },
    // The answers are not kept longer than the screen, and a figure is never an old one.
    gcTime: 0,
    staleTime: 0,
    retry: (count, error) => count < 2 && error.outcomeUnknown,
  })
}

interface ApplyInput {
  answers: Answers
  previewId: string
}

/** Stores what the preview showed. The screen asks about a shortfall and old budgets before calling it. */
export function useApplyOnboarding() {
  return useMoneyRequest<User, ApplyInput>(({ answers, previewId }) => ({
    url: '/v1/onboarding/apply',
    body: { answers, preview_id: previewId, acknowledge_shortfall: true, replace_budgets: true },
  }))
}

export function useSkipOnboarding() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: async () => (await api.post<User>('/v1/onboarding/skip')).data,
    onSuccess: (user) => queryClient.setQueryData(['me'], user),
  })
}
