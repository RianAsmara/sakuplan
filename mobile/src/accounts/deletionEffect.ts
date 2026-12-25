import { formatRupiah } from '../format/money'

/** What deleting an account does to safe-to-spend. `to` is where the money goes, if anywhere. */
export function deletionEffect(
  balance: number,
  spendable: boolean,
  to?: { spendable: boolean },
): string {
  const change = (to?.spendable ? balance : 0) - (spendable ? balance : 0)
  if (change === 0) return 'Angka aman belanja sampai gajian tidak berubah.'
  return change < 0
    ? `Angka aman belanja sampai gajian berkurang ${formatRupiah(-change)}.`
    : `Angka aman belanja sampai gajian bertambah ${formatRupiah(change)}.`
}
