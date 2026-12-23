import { toDateOnly } from '../format/date'

/** "sakuplan-ekspor-2026-12-24-0915.json"; the time keeps a second export from colliding. */
export function exportFileName(now: Date): string {
  const time = [now.getHours(), now.getMinutes()].map((n) => String(n).padStart(2, '0')).join('')
  return `sakuplan-ekspor-${toDateOnly(now)}-${time}.json`
}

// expo-file-system rejects with ERR_PICKER_CANCELLED on Android and
// ERR_FILE_PICKING_CANCELLED on iOS when the user closes the folder picker.
export function isPickerCancelled(error: unknown): boolean {
  const code = (error as { code?: unknown } | null)?.code
  return typeof code === 'string' && code.endsWith('_CANCELLED')
}
