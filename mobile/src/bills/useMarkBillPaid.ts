import { useMoneyRequest } from '../api/useMoneyRequest'
import { noonUTC } from '../format/date'
import { billPaymentAttempts } from './billPaymentAttempts'
import type { components } from '../api/client'

type BillOccurrence = components['schemas']['BillOccurrence']

/** `dueDate` is the bill's `next_due_date`, a calendar date. */
export function useMarkBillPaid() {
  return useMoneyRequest<BillOccurrence, { billId: string; name: string; dueDate: string }>(
    ({ billId, dueDate }) => {
      const url = `/v1/bills/${billId}/occurrences`
      return { url, body: { due_date: noonUTC(dueDate) }, identity: `${url} ${dueDate}` }
    },
    { attempts: billPaymentAttempts },
  )
}
