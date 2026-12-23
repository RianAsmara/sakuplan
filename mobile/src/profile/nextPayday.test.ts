import { toDateOnly } from '../format/date'
import { nextPayday } from './nextPayday'

describe('nextPayday', () => {
  it.each([
    ['later this month', 25, new Date(2026, 7, 5), '2026-08-25'],
    ['payday itself moves to next month', 25, new Date(2026, 7, 25, 9), '2026-09-25'],
    ['a short month uses its last day', 31, new Date(2027, 0, 31, 9), '2027-02-28'],
    ['a leap year', 31, new Date(2028, 0, 31, 9), '2028-02-29'],
    ['across the new year', 1, new Date(2026, 11, 24), '2027-01-01'],
  ])('%s', (_name, payday, now, expected) => {
    expect(toDateOnly(nextPayday(payday, now))).toBe(expected)
  })
})
