import type { components } from '../api/client'

export type NotificationType = components['schemas']['NotificationType']

const LABELS: Record<NotificationType, string> = {
  bill_reminder: 'Pengingat tagihan',
  budget_80: 'Anggaran terpakai 80%',
  budget_exceeded: 'Anggaran terlampaui',
  daily_spending: 'Batas belanja harian',
  goal_behind: 'Target tabungan tertinggal',
  weekly_summary: 'Ringkasan mingguan',
}

/** Display order; the Record above makes a new API type a compile error. */
export const NOTIFICATION_TYPES = Object.keys(LABELS) as NotificationType[]

export function notificationTypeLabel(type: NotificationType): string {
  return LABELS[type]
}
