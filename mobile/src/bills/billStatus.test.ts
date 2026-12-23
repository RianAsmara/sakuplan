import { billStatus } from './billStatus'

describe('billStatus', () => {
  const lateEvening = new Date(2026, 7, 5, 23, 30)

  it.each([
    ['2026-07-20', 'Terlambat 16 hari (20 Jul 2026)', true, true, true],
    ['2026-08-04', 'Terlambat 1 hari (4 Agu 2026)', true, true, true],
    ['2026-08-05', 'Jatuh tempo hari ini', false, true, true],
    ['2026-08-06', 'Jatuh tempo 6 Agu 2026, 1 hari lagi', false, false, true],
    ['2026-09-05', 'Berikutnya 5 Sep 2026', false, false, false],
    [undefined, 'Tidak aktif', false, false, false],
  ])('%s', (due, label, overdue, needsAttention, payable) => {
    expect(billStatus(due, lateEvening)).toEqual({ label, overdue, needsAttention, payable })
  })
})
