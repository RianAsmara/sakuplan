import { api } from '../api/client'
import { useSave } from '../api/useSave'
import type { components } from '../api/client'

type CreateGoalRequest = components['schemas']['CreateGoalRequest']
type Goal = components['schemas']['Goal']

export function useCreateGoal() {
  return useSave((input: CreateGoalRequest) => api.post<Goal>('/v1/goals', input))
}
