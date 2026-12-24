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
  const busy = markPaid.isPending || markPaid.unclear !== null

  function pay(bill: Bill) {
    if (!bill.next_due_date || busy) return
    reverse.reset()
    const { name } = bill
    markPaid.mutate(
      { billId: bill.id, name, dueDate: bill.next_due_date },
      { onSuccess: (occurrence) => setLastPaid({ name, transactionId: occurrence.transaction_id }) },
    )
  }

  /** Repeats the payment without a clear answer, not whatever is due by now. */
  function retryPay() {
    const name = markPaid.unclear?.name ?? ''
    markPaid.retry({
      onSuccess: (occurrence) => setLastPaid({ name, transactionId: occurrence.transaction_id }),
    })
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
    retryPay,
    giveUpPay: markPaid.giveUp,
    /** The bill whose payment has no clear answer. */
    unclearName: markPaid.unclear?.name ?? null,
    undo,
    lastPaid,
    busy,
    payingId: markPaid.isPending ? markPaid.variables.billId : null,
    paying: markPaid.isPending,
    undoing: reverse.isPending,
    payError: markPaid.error,
    undoError: reverse.error,
  }
}
