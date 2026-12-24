import { useMoneyRequest } from '../api/useMoneyRequest'
import type { components } from '../api/client'

type CreateTransactionRequest = components['schemas']['CreateTransactionRequest']
type Transaction = components['schemas']['Transaction']

export function useCreateTransaction() {
  return useMoneyRequest<Transaction, CreateTransactionRequest>((body) => ({
    url: '/v1/transactions',
    body,
  }))
}
