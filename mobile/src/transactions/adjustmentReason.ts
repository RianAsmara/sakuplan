export type AdjustmentDirection = 'increase' | 'decrease'

/** The API lowers the balance when the reason starts with "debit:", and raises it otherwise. */
export function adjustmentReason(direction: AdjustmentDirection, typed: string): string {
  const reason = typed.trim().replace(/^(debit:\s*)+/i, '')
  return direction === 'decrease' ? `debit:${reason}` : reason
}
