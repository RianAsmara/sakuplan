import { addMonths, endOfMonth, formatMonthShortID, startOfMonth, toDateOnly } from '../format/date'
import type { components } from '../api/client'

type TrendPoint = components['schemas']['CashFlowTrendPoint']

/** Date-only range covering the current month and the `count - 1` before it. */
export function trailingMonthsRange(now: Date, count: number): { start: string; end: string } {
  return {
    start: toDateOnly(addMonths(now, 1 - count)),
    end: toDateOnly(endOfMonth(now)),
  }
}

export function currentMonthRange(now: Date): { start: string; end: string } {
  return { start: toDateOnly(startOfMonth(now)), end: toDateOnly(endOfMonth(now)) }
}

/**
 * Chart series for the trailing `count` months, oldest first. Buckets are
 * matched on the calendar month written in `bucket_start`, not on the instant
 * it denotes: a UTC midnight is still the previous month west of Greenwich.
 */
export function monthSeries(
  trend: TrendPoint[],
  now: Date,
  count: number,
): { months: string[]; income: number[]; expenses: number[] } {
  const byMonth = new Map(trend.map((point) => [point.bucket_start.slice(0, 7), point]))
  const dates = Array.from({ length: count }, (_, index) => addMonths(now, index + 1 - count))
  const points = dates.map((date) => byMonth.get(toDateOnly(date).slice(0, 7)))
  return {
    months: dates.map(formatMonthShortID),
    income: points.map((point) => point?.income ?? 0),
    expenses: points.map((point) => point?.expenses ?? 0),
  }
}
