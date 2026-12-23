import { useMutation, useQueryClient } from '@tanstack/react-query'
import { ApiError, statusFromError } from '../api/errors'
import { postOnce } from '../api/postOnce'
import { refreshFigures } from '../api/refreshFigures'
import type { components } from '../api/client'

type BillOccurrence = components['schemas']['BillOccurrence']

/** `dueDate` is the bill's `next_due_date`, a calendar date. */
export function useMarkBillPaid() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: async ({ billId, dueDate }: { billId: string; dueDate: string }) => {
      try {
        return await postOnce<BillOccurrence>(`/v1/bills/${billId}/occurrences`, {
          // The API reads the day in the user's timezone. Noon UTC is that same
          // day everywhere from UTC-12 to UTC+11.
          due_date: `${dueDate}T12:00:00Z`,
        })
      } catch (error) {
        throw new ApiError('failed_to_mark_bill_paid', statusFromError(error))
      }
    },
    onSuccess: () => refreshFigures(queryClient),
  })
}
