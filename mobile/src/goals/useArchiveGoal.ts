import { api } from '../api/client'
import { useSave } from '../api/useSave'
import type { components } from '../api/client'

type Goal = components['schemas']['Goal']
type UpdateGoalRequest = components['schemas']['UpdateGoalRequest']

export function useArchiveGoal() {
  return useSave((goalId: string) => {
    const body: UpdateGoalRequest = { status: 'archived' }
    return api.patch<Goal>(`/v1/goals/${goalId}`, body)
  })
}
