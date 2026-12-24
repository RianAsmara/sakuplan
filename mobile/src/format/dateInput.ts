import { toDateOnly } from './date'

/** Puts the slashes in while typing: 31122027 becomes 31/12/2027. */
export function formatDateInput(raw: string): string {
  const digits = raw.replace(/\D/g, '').slice(0, 8)
  return [digits.slice(0, 2), digits.slice(2, 4), digits.slice(4)].filter(Boolean).join('/')
}

/** Reads DD/MM/YYYY as a calendar date (YYYY-MM-DD), or null when there is no such day. */
export function parseDateInput(text: string): string | null {
  const match = /^(\d{2})\/(\d{2})\/(\d{4})$/.exec(text)
  if (!match) return null
  const [, day, month, year] = match
  const dateOnly = `${year}-${month}-${day}`
  // The 31st of a short month rolls over to another date.
  return toDateOnly(new Date(Number(year), Number(month) - 1, Number(day))) === dateOnly ? dateOnly : null
}
