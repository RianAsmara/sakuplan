import { addMonths, daysBetween } from '../format/date'
import { currentBillPeriodDueDate, nextBillOccurrence } from './nextBillOccurrence'

/** The API accepts a first due date at most this far from today. */
const MAX_DAYS = 366

/** The due dates before today that may still be unpaid, latest first. */
export function pastDueDates(dueDay: number, today: Date): Date[] {
  return Array.from({ length: 13 }, (_, months) => currentBillPeriodDueDate(dueDay, addMonths(today, -months))).filter(
    (due) => {
      const age = daysBetween(due, today)
      return age > 0 && age <= MAX_DAYS
    },
  )
}

/** The next due date, today included, and the one after it. */
export function upcomingDueDates(dueDay: number, today: Date): [Date, Date] {
  const next = nextBillOccurrence(dueDay, today)
  return [next, currentBillPeriodDueDate(dueDay, addMonths(next, 1))]
}
