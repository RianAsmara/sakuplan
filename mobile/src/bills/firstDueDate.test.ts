import { toDateOnly } from '../format/date'
import { pastDueDates, upcomingDueDates } from './firstDueDate'

const past = (day: number, today: Date) => pastDueDates(day, today).map(toDateOnly)
const upcoming = (day: number, today: Date) => upcomingDueDates(day, today).map(toDateOnly)

it('lists past due dates, latest first, for up to 366 days', () => {
  const dates = past(20, new Date(2026, 11, 25))
  expect(dates.slice(0, 2)).toEqual(['2026-12-20', '2026-11-20'])
  // 20 December 2025 is 370 days ago.
  expect(dates.at(-1)).toBe('2026-01-20')
})

it('does not call a bill due today overdue', () => {
  expect(past(25, new Date(2026, 11, 25))[0]).toBe('2026-11-25')
  expect(upcoming(25, new Date(2026, 11, 25))).toEqual(['2026-12-25', '2027-01-25'])
})

it('moves a missing day to the end of the month', () => {
  expect(past(31, new Date(2027, 2, 5)).slice(0, 2)).toEqual(['2027-02-28', '2027-01-31'])
  expect(upcoming(31, new Date(2027, 0, 31))).toEqual(['2027-01-31', '2027-02-28'])
})
