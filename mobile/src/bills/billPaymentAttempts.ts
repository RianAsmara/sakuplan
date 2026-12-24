import type { Attempts } from '../api/postOnce'

/**
 * Shared by Beranda and the bill list: a bill and its due date are the same
 * payment wherever the button is pressed, and the API accepts only one.
 */
export const billPaymentAttempts: Attempts = new Map()

/**
 * After a reversal, paying a bill is a new request. Repeating the old key would
 * return the reversed payment and leave the bill unpaid.
 */
export function forgetBillPayments() {
  billPaymentAttempts.clear()
}
