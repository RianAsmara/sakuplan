/** The next payday strictly after today; a missing day moves to the month's last day. */
export function nextPayday(payday: number, now: Date): Date {
  const inMonth = (month: number) => {
    const lastDay = new Date(now.getFullYear(), month + 1, 0).getDate()
    return new Date(now.getFullYear(), month, Math.min(payday, lastDay))
  }
  const thisMonth = inMonth(now.getMonth())
  return thisMonth > now ? thisMonth : inMonth(now.getMonth() + 1)
}
