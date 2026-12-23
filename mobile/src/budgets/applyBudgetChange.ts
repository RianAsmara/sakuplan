import type { QueryClient } from '@tanstack/react-query'
import type { components } from '../api/client'

type Budget = components['schemas']['Budget']

/**
 * Shows the budget the API returned and refetches everything derived from it.
 * The ['planning'] prefix covers safe-to-spend and the AI suggestions. Resolves
 * once the visible queries are fresh.
 */
export function applyBudgetChange(queryClient: QueryClient, budget: Budget): Promise<unknown> {
  queryClient.setQueryData(['budgets', 'active'], budget)
  return Promise.all(
    ['budgets', 'planning', 'dashboard', 'reports'].map((key) =>
      queryClient.invalidateQueries({ queryKey: [key] }),
    ),
  )
}
