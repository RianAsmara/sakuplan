// Fixed Indonesian month tables. These match what `toLocaleDateString('id-ID', ...)`
// currently produces in this project's test/build environment (verified directly) -
// hardcoding them makes the output identical on every device instead of depending on
// whichever ICU data (if any) Hermes finds on that device at runtime.
const MONTHS_SHORT = ['Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun', 'Jul', 'Agu', 'Sep', 'Okt', 'Nov', 'Des']
const MONTHS_LONG = [
  'Januari',
  'Februari',
  'Maret',
  'April',
  'Mei',
  'Juni',
  'Juli',
  'Agustus',
  'September',
  'Oktober',
  'November',
  'Desember',
]

export function toRFC3339(date: Date): string {
  return date.toISOString()
}

export function formatDateID(iso: string): string {
  const d = new Date(iso)
  return `${d.getDate()} ${MONTHS_SHORT[d.getMonth()]} ${d.getFullYear()}`
}

export function formatMonthYearID(date: Date): string {
  return `${MONTHS_LONG[date.getMonth()]} ${date.getFullYear()}`
}

export function formatMonthShortID(date: Date): string {
  return MONTHS_SHORT[date.getMonth()]
}

export function formatMonthLongID(date: Date): string {
  return MONTHS_LONG[date.getMonth()]
}

export function startOfMonth(date: Date): Date {
  return new Date(date.getFullYear(), date.getMonth(), 1)
}

export function endOfMonth(date: Date): Date {
  return new Date(date.getFullYear(), date.getMonth() + 1, 0)
}

export function addMonths(date: Date, months: number): Date {
  return new Date(date.getFullYear(), date.getMonth() + months, 1)
}

export function daysAgo(date: Date, days: number): Date {
  const copy = new Date(date)
  copy.setDate(copy.getDate() - days)
  return copy
}

export function daysAhead(date: Date, days: number): Date {
  return daysAgo(date, -days)
}

export function toDateOnly(date: Date): string {
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

/** Reads a calendar date (YYYY-MM-DD) as local midnight. `new Date` reads it as UTC. */
export function fromDateOnly(value: string): Date {
  const [year, month, day] = value.slice(0, 10).split('-').map(Number)
  return new Date(year, month - 1, day)
}

/**
 * A calendar date (YYYY-MM-DD) as an instant for the API, which reads the day in
 * the user's timezone. Noon UTC is that same day everywhere from UTC-12 to UTC+11.
 */
export const noonUTC = (dateOnly: string) => `${dateOnly}T12:00:00Z`

/** Whole calendar days from `from` to `to`; negative when `to` is earlier. */
export function daysBetween(from: Date, to: Date): number {
  const utcDay = (date: Date) => Date.UTC(date.getFullYear(), date.getMonth(), date.getDate())
  return (utcDay(to) - utcDay(from)) / 86_400_000
}
