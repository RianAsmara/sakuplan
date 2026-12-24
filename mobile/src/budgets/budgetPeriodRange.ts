import { formatDateID, fromDateOnly } from '../format/date'
import { currentMonthRange } from '../reports/monthSeries'
import type { components } from '../api/client'

type Budget = components['schemas']['Budget']
type Period = Pick<Budget, 'start_date' | 'end_date'>

/**
 * Date-only range of the active budget, or of the current month without one.
 * Budget dates are calendar dates sent as UTC midnights, so the date is read
 * from the string rather than converted to local time.
 */
export function budgetPeriodRange(
  budget: Period | null | undefined,
  now: Date,
): { start: string; end: string } {
  if (!budget) return currentMonthRange(now)
  return { start: budget.start_date.slice(0, 10), end: budget.end_date.slice(0, 10) }
}

/** "1 Agu 2026 sampai 31 Agu 2026" */
export function budgetPeriodLabel(budget: Period): string {
  const date = (value: string) => formatDateID(fromDateOnly(value).toISOString())
  return `${date(budget.start_date)} sampai ${date(budget.end_date)}`
}
