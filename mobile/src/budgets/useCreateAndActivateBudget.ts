import { useMutation, useQueryClient } from '@tanstack/react-query'
import { api } from '../api/client'
import { ApiError, errorBody, statusFromError } from '../api/errors'
import { applyBudgetChange } from './applyBudgetChange'
import type { components } from '../api/client'

type CreateBudgetRequest = components['schemas']['CreateBudgetRequest']
type Budget = components['schemas']['Budget']
export type BudgetShortfall = NonNullable<
  components['schemas']['BudgetShortfallError']['error']['details']
>

/** The figures of a 409 BUDGET_SHORTFALL, or null for any other error. */
export function shortfallOf(error: unknown): BudgetShortfall | null {
  return error instanceof ApiError && error.code === 'BUDGET_SHORTFALL' && error.details
    ? (error.details as BudgetShortfall)
    : null
}

/**
 * Creates a draft and activates it. When activation fails the draft exists
 * already, so pass its id as `draftId` to continue instead of creating another.
 */
export function useCreateAndActivateBudget() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: async ({
      input,
      draftId,
      acknowledgeShortfall,
      onDraft,
    }: {
      input: CreateBudgetRequest
      draftId: string | null
      acknowledgeShortfall: boolean
      onDraft: (id: string) => void
    }) => {
      let id = draftId
      if (!id) {
        try {
          const { data } = await api.post<Budget>('/v1/budgets', input)
          id = data.id
          onDraft(id)
        } catch (error) {
          throw new ApiError(
            'failed_to_create_budget_draft',
            statusFromError(error),
            errorBody(error),
          )
        }
      }

      try {
        const { data } = await api.post<Budget>(`/v1/budgets/${id}/activate`, {
          acknowledge_shortfall: acknowledgeShortfall,
        })
        return data
      } catch (error) {
        throw new ApiError('failed_to_activate_budget', statusFromError(error), errorBody(error))
      }
    },
    onSuccess: (budget) => applyBudgetChange(queryClient, budget),
  })
}
