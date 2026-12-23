import { formatRupiah, parseRupiahInput } from '../format/money'

/** Groups digits while typing. Unlike RupiahInput it keeps "0" apart from empty. */
export function formatAllocationInput(raw: string): string {
  return /\d/.test(raw) ? formatRupiah(parseRupiahInput(raw)).replace('Rp', '') : ''
}

/**
 * The amount to save, or null when the edit should just close: SCREENS.md §3
 * says an empty or invalid value cancels, and an unchanged one has nothing to save.
 */
export function allocationToSave(input: string, current: number): number | null {
  if (!/\d/.test(input)) return null
  const amount = parseRupiahInput(input)
  if (!Number.isSafeInteger(amount) || amount === current) return null
  return amount
}

export function allocationErrorMessage(status: number): string {
  return status === 409
    ? 'Total alokasi melebihi pemasukan yang diharapkan. Kurangi jumlahnya, lalu simpan lagi.'
    : 'Gagal menyimpan alokasi. Coba lagi.'
}
