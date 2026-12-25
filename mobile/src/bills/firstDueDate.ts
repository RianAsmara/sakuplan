import { addMonths, daysBetween, toDateOnly } from '../format/date'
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

/** What the user said about a bill's due dates so far. */
export interface DueAnswers {
  dayText: string
  overdue?: 'yes' | 'no'
  /** The oldest due date that is still unpaid, when something is overdue. */
  since?: string
  paid?: 'yes' | 'no'
}

/** The dates to ask about, or null while there is no valid due day. */
export function dueDateOptions(answers: DueAnswers, today: Date) {
  const day = Number(answers.dayText)
  if (!(day >= 1 && day <= 31)) return null
  const past = pastDueDates(day, today).map(toDateOnly)
  const [next, afterNext] = upcomingDueDates(day, today).map(toDateOnly)
  // Another due day changes the dates, and an earlier choice may no longer be one of them.
  return { past, next, afterNext, since: past.find((date) => date === answers.since) }
}

/** The oldest unpaid due date. Undefined until everything is answered: a guess would leave money unreserved. */
export function firstDueDateOf(answers: DueAnswers, today: Date): string | undefined {
  const options = dueDateOptions(answers, today)
  if (!options) return undefined
  if (answers.overdue === 'yes') return options.since
  if (answers.overdue !== 'no' || !answers.paid) return undefined
  return answers.paid === 'yes' ? options.afterNext : options.next
}
