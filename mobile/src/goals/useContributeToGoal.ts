import { useMoneyRequest } from '../api/useMoneyRequest'
import type { components } from '../api/client'

type GoalContribution = components['schemas']['GoalContribution']

export function useContributeToGoal() {
  return useMoneyRequest<GoalContribution, { goalId: string; accountId: string; amount: number }>(
    ({ goalId, accountId, amount }) => ({
      url: `/v1/goals/${goalId}/contributions`,
      body: { account_id: accountId, amount },
    }),
  )
}
