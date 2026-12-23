import { useState } from 'react'
import { useReverseTransaction } from '../transactions/useReverseTransaction'
import { useMarkBillPaid } from './useMarkBillPaid'
import type { components } from '../api/client'

type Bill = components['schemas']['Bill']

/** Marks a bill paid and offers to undo the last one, by reversing its transaction. */
export function usePayBill() {
  const markPaid = useMarkBillPaid()
  const reverse = useReverseTransaction()
  const [lastPaid, setLastPaid] = useState<{ name: string; transactionId: string } | null>(null)

  function pay(bill: Bill) {
    if (!bill.next_due_date || markPaid.isPending) return
    reverse.reset()
    markPaid.mutate(
      { billId: bill.id, dueDate: bill.next_due_date },
      {
        onSuccess: (occurrence) =>
          setLastPaid({ name: bill.name, transactionId: occurrence.transaction_id }),
      },
    )
  }

  function undo() {
    if (!lastPaid || reverse.isPending) return
    reverse.mutate(
      { id: lastPaid.transactionId, reason: 'Batal menandai tagihan lunas' },
      { onSuccess: () => setLastPaid(null) },
    )
  }

  return {
    pay,
    undo,
    lastPaid,
    payingId: markPaid.isPending ? markPaid.variables.billId : null,
    undoing: reverse.isPending,
    payError: markPaid.error,
    undoError: reverse.error,
  }
}
