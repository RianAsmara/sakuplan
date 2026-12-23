import { useMutation, useQueryClient } from '@tanstack/react-query'
import { ApiError, statusFromError } from '../api/errors'
import { postOnce } from '../api/postOnce'
import { refreshFigures } from '../api/refreshFigures'
import type { components } from '../api/client'

type GoalContribution = components['schemas']['GoalContribution']

export function useContributeToGoal() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: async ({
      goalId,
      accountId,
      amount,
    }: {
      goalId: string
      accountId: string
      amount: number
    }) => {
      try {
        return await postOnce<GoalContribution>(`/v1/goals/${goalId}/contributions`, {
          account_id: accountId,
          amount,
        })
      } catch (error) {
        throw new ApiError('failed_to_contribute_to_goal', statusFromError(error))
      }
    },
    onSuccess: () => refreshFigures(queryClient),
  })
}
