import { formatDateID } from '../format/date'

const MINUTE = 60_000
const HOUR = 60 * MINUTE
const DAY = 24 * HOUR

export function lastActiveLabel(lastActiveAt: string, current: boolean, now: Date): string {
  if (current) return 'Aktif sekarang'
  // A server clock slightly ahead of the phone's must not produce a negative age.
  const age = Math.max(0, now.getTime() - new Date(lastActiveAt).getTime())
  if (age < MINUTE) return 'Baru saja'
  if (age < HOUR) return `${Math.floor(age / MINUTE)} menit lalu`
  if (age < DAY) return `${Math.floor(age / HOUR)} jam lalu`
  if (age < 30 * DAY) return `${Math.floor(age / DAY)} hari lalu`
  return formatDateID(lastActiveAt)
}
