import { ConfirmAction } from '../components/ConfirmAction'
import { useStopBill } from './useStopBill'
import type { components } from '../api/client'

export function StopBill({ bill }: { bill: components['schemas']['Bill'] }) {
  const stop = useStopBill()
  return (
    <ConfirmAction
      label="Hentikan tagihan"
      accessibilityLabel={`Hentikan tagihan ${bill.name}`}
      consequence={`Uang untuk ${bill.name} tidak lagi disisihkan, termasuk yang terlambat dan belum dibayar. Angka aman belanja bisa naik, padahal yang belum dibayar mungkin masih harus kamu bayar. Riwayat pembayarannya tetap ada.`}
      pending={stop.isPending}
      error={stop.error}
      onConfirm={() => stop.mutate(bill.id)}
      onCancel={stop.reset}
    />
  )
}
