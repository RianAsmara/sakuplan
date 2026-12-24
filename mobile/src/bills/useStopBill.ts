import { api } from '../api/client'
import { useSave } from '../api/useSave'
import type { components } from '../api/client'

type Bill = components['schemas']['Bill']
type UpdateBillRequest = components['schemas']['UpdateBillRequest']

export function useStopBill() {
  return useSave((billId: string) => {
    const body: UpdateBillRequest = { active: false }
    return api.patch<Bill>(`/v1/bills/${billId}`, body)
  })
}
