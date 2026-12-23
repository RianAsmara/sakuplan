import { daysBetween, formatDateID, fromDateOnly } from '../format/date'

export interface BillStatus {
  label: string
  overdue: boolean
  /** Due today or earlier. */
  needsAttention: boolean
  /** Next month's bill cannot be paid with a stray second press. */
  payable: boolean
}

/** Describes a bill from `next_due_date`, its oldest unpaid due date. */
export function billStatus(nextDueDate: string | undefined, now: Date): BillStatus {
  if (!nextDueDate) {
    return { label: 'Tidak aktif', overdue: false, needsAttention: false, payable: false }
  }
  const due = fromDateOnly(nextDueDate)
  const days = daysBetween(now, due)
  const date = formatDateID(due.toISOString())
  if (days < 0) {
    return { label: `Terlambat ${-days} hari (${date})`, overdue: true, needsAttention: true, payable: true }
  }
  if (days === 0) {
    return { label: 'Jatuh tempo hari ini', overdue: false, needsAttention: true, payable: true }
  }
  const thisMonth = due.getMonth() === now.getMonth() && due.getFullYear() === now.getFullYear()
  return thisMonth
    ? { label: `Jatuh tempo ${date}, ${days} hari lagi`, overdue: false, needsAttention: false, payable: true }
    : { label: `Berikutnya ${date}`, overdue: false, needsAttention: false, payable: false }
}
