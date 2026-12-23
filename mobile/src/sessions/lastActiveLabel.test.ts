import { lastActiveLabel } from './lastActiveLabel'

const now = new Date('2026-08-05T12:00:00.000Z')

describe('lastActiveLabel', () => {
  it('ignores the timestamp for the current session', () => {
    expect(lastActiveLabel('2026-08-01T12:00:00.000Z', true, now)).toBe('Aktif sekarang')
  })

  it.each([
    ['2026-08-05T11:59:30.000Z', 'Baru saja'],
    ['2026-08-05T12:00:30.000Z', 'Baru saja'],
    ['2026-08-05T11:15:00.000Z', '45 menit lalu'],
    ['2026-08-05T09:00:00.000Z', '3 jam lalu'],
    ['2026-08-03T11:00:00.000Z', '2 hari lalu'],
    ['2026-06-05T12:00:00.000Z', '5 Jun 2026'],
  ])('labels %p as %p', (lastActiveAt, expected) => {
    expect(lastActiveLabel(lastActiveAt, false, now)).toBe(expected)
  })
})
