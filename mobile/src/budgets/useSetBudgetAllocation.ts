import { useMutation, useQueryClient } from '@tanstack/react-query'
import { api } from '../api/client'
import { ApiError, statusFromError } from '../api/errors'
import { applyBudgetChange } from './applyBudgetChange'
import type { components } from '../api/client'

type Budget = components['schemas']['Budget']
type SetBudgetAllocationRequest = components['schemas']['SetBudgetAllocationRequest']

export function useSetBudgetAllocation() {
  const queryClient = useQueryClient()
  return useMutation<Budget, ApiError, { budgetId: string; categoryId: string; amount: number }>({
    mutationFn: async ({ budgetId, categoryId, amount }) => {
      const body: SetBudgetAllocationRequest = { amount }
      try {
        const { data } = await api.put<Budget>(
          `/v1/budgets/${budgetId}/allocations/${categoryId}`,
          body,
        )
        return data
      } catch (error) {
        throw new ApiError('failed_to_set_budget_allocation', statusFromError(error))
      }
    },
    onSuccess: (budget) => applyBudgetChange(queryClient, budget),
  })
}
