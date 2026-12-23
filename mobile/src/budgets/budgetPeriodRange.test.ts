import { budgetPeriodRange } from './budgetPeriodRange'

describe('budgetPeriodRange', () => {
  const now = new Date(2026, 7, 15)

  it('uses the budget dates as calendar dates', () => {
    const budget = { start_date: '2026-08-01T00:00:00Z', end_date: '2026-08-31T00:00:00Z' }
    expect(budgetPeriodRange(budget, now)).toEqual({ start: '2026-08-01', end: '2026-08-31' })
  })

  it('falls back to the current month without a budget', () => {
    expect(budgetPeriodRange(null, now)).toEqual({ start: '2026-08-01', end: '2026-08-31' })
    expect(budgetPeriodRange(undefined, now)).toEqual({ start: '2026-08-01', end: '2026-08-31' })
  })
})
