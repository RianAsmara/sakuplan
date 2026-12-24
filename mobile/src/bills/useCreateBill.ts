import { api } from '../api/client'
import { useSave } from '../api/useSave'
import type { components } from '../api/client'

type CreateBillRequest = components['schemas']['CreateBillRequest']
type Bill = components['schemas']['Bill']

export function useCreateBill() {
  return useSave((input: CreateBillRequest) => api.post<Bill>('/v1/bills', input))
}
