import { ConfirmAction } from '../components/ConfirmAction'
import { formatRupiah } from '../format/money'
import { useArchiveGoal } from './useArchiveGoal'

export function ArchiveGoal({ goal, contributed }: { goal: { id: string; name: string }; contributed: number }) {
  const archive = useArchiveGoal()
  const kept =
    contributed > 0
      ? ` ${formatRupiah(contributed)} yang sudah disetor tetap tercatat dan tidak kembali ke saldo akunmu.`
      : ''
  return (
    <ConfirmAction
      label="Arsipkan target"
      accessibilityLabel={`Arsipkan target ${goal.name}`}
      consequence={`Komitmen untuk ${goal.name} tidak lagi disisihkan, jadi angka aman belanja bisa naik.${kept}`}
      pending={archive.isPending}
      error={archive.error}
      onConfirm={() => archive.mutate(goal.id)}
      onCancel={archive.reset}
    />
  )
}
