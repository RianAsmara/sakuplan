import { useQuery } from '@tanstack/react-query'
import { api } from '../api/client'
import type { components } from '../api/client'

export type NextBudget = components['schemas']['NextBudget']

/**
 * The API's proposal for the present payday cycle. Ask only while no budget covers
 * today. `reader` keeps the answers of two screens apart, so that a form never
 * starts from figures another screen loaded earlier.
 */
export function useNextBudget(reader: string, enabled = true) {
  return useQuery({
    queryKey: ['budgets', 'next', reader],
    queryFn: async () => (await api.get<NextBudget>('/v1/budgets/next')).data,
    enabled,
    gcTime: 0,
  })
}
