import { useMoneyRequest } from '../api/useMoneyRequest'
import { forgetBillPayments } from '../bills/billPaymentAttempts'
import type { components } from '../api/client'

type Transaction = components['schemas']['Transaction']

export function useReverseTransaction() {
  return useMoneyRequest<Transaction, { id: string; reason: string }>(
    ({ id, reason }) => ({ url: `/v1/transactions/${id}/reverse`, body: { reason } }),
    { onMaybeSaved: forgetBillPayments },
  )
}
