import { currentMonthRange, monthSeries, trailingMonthsRange } from './monthSeries'

const point = (bucket_start: string, income: number, expenses: number) => ({
  bucket_start,
  income,
  expenses,
  net: income - expenses,
})

describe('trailingMonthsRange', () => {
  it('spans six months across a year boundary', () => {
    expect(trailingMonthsRange(new Date(2026, 1, 15), 6)).toEqual({
      start: '2025-09-01',
      end: '2026-02-28',
    })
  })

  it('does not skip a month when today is the 31st', () => {
    expect(trailingMonthsRange(new Date(2026, 7, 31), 6)).toEqual({
      start: '2026-03-01',
      end: '2026-08-31',
    })
  })
})

describe('currentMonthRange', () => {
  it('covers the whole calendar month', () => {
    expect(currentMonthRange(new Date(2026, 11, 24))).toEqual({
      start: '2026-12-01',
      end: '2026-12-31',
    })
  })
})

describe('monthSeries', () => {
  const now = new Date(2026, 1, 15)

  it('lines buckets up with their month and keeps the order oldest first', () => {
    const trend = [
      point('2026-02-01T00:00:00Z', 30, 3),
      point('2025-12-01T00:00:00+07:00', 10, 1),
      point('2026-01-01T00:00:00Z', 20, 2),
    ]
    expect(monthSeries(trend, now, 3)).toEqual({
      months: ['Des', 'Jan', 'Feb'],
      income: [10, 20, 30],
      expenses: [1, 2, 3],
    })
  })

  it('fills missing months with zero and ignores buckets outside the window', () => {
    const trend = [point('2025-01-01T00:00:00Z', 99, 99), point('2026-01-01T00:00:00Z', 20, 2)]
    expect(monthSeries(trend, now, 3)).toEqual({
      months: ['Des', 'Jan', 'Feb'],
      income: [0, 20, 0],
      expenses: [0, 2, 0],
    })
  })
})
