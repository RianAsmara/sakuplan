import { currentMonthRange } from '../reports/monthSeries'
import type { components } from '../api/client'

type Budget = components['schemas']['Budget']

/**
 * Date-only range of the active budget, or of the current month without one.
 * Budget dates are calendar dates sent as UTC midnights, so the date is read
 * from the string rather than converted to local time.
 */
export function budgetPeriodRange(
  budget: Pick<Budget, 'start_date' | 'end_date'> | null | undefined,
  now: Date,
): { start: string; end: string } {
  if (!budget) return currentMonthRange(now)
  return { start: budget.start_date.slice(0, 10), end: budget.end_date.slice(0, 10) }
}
