import { formatDateID } from '../format/date'

// The three unpaid branches of SCREENS.md §7's status line. The first branch,
// 'paid', is decided by isPaidForPeriod before this is called.
export function billUrgency(
  dueDateIso: string,
  now: Date
): { label: string; color: '$peringatan' | '$kulit' } {
  const due = new Date(dueDateIso)
  const days = Math.round((due.getTime() - now.getTime()) / 86_400_000)

  if (days < 0) {
    return { label: `Lewat jatuh tempo ${Math.abs(days)} hari`, color: '$peringatan' }
  }
  if (days === 0) {
    return { label: 'Jatuh tempo hari ini', color: '$peringatan' }
  }
  return { label: `Jatuh tempo ${formatDateID(dueDateIso)} (${days} hari lagi)`, color: '$kulit' }
}
