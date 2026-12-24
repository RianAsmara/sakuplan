import { useState } from 'react'
import { XStack, YStack } from 'tamagui'
import { ErrorBanner } from '../components/ErrorBanner'
import {
  ButtonLabel,
  FieldLabel,
  Meta,
  PrimaryButton,
  SecondaryButton,
  SectionHeading,
} from '../components/primitives'
import { RupiahInput } from '../components/RupiahInput'
import { TextField } from '../components/TextField'
import { UnclearOutcome } from '../components/UnclearOutcome'
import { formatDateID, fromDateOnly, noonUTC, toDateOnly } from '../format/date'
import { formatDateInput, parseDateInput } from '../format/dateInput'
import { useToday } from '../time/today'
import { useCreateGoal } from './useCreateGoal'

export function GoalForm({ onClose }: { onClose: () => void }) {
  const today = useToday()
  const createGoal = useCreateGoal()
  const [name, setName] = useState('')
  const [target, setTarget] = useState(0)
  const [dateText, setDateText] = useState('')
  const [commitment, setCommitment] = useState(0)

  if (createGoal.error?.outcomeUnknown) {
    return (
      <UnclearOutcome leaveLabel="Lihat daftar target" onLeave={onClose}>
        {`Belum ada jawaban dari server, jadi belum pasti ${name.trim()} tersimpan. Periksa daftar target dulu sebelum menambahkannya lagi, supaya tidak tercatat dua kali.`}
      </UnclearOutcome>
    )
  }

  const date = parseDateInput(dateText)
  // Both are YYYY-MM-DD, so they compare as text.
  const dateValid = date !== null && date > toDateOnly(today)
  const canSave =
    name.trim() !== '' && target > 0 && (dateText === '' || dateValid) && !createGoal.isPending

  function handleSave() {
    if (!canSave) return
    createGoal.mutate(
      {
        name: name.trim(),
        target_amount: target,
        target_date: date ? noonUTC(date) : undefined,
        monthly_commitment: commitment,
        priority: 0,
      },
      { onSuccess: onClose },
    )
  }

  return (
    <YStack gap="$5">
      <SectionHeading>Tambah target tabungan</SectionHeading>
      <YStack gap="$1">
        <FieldLabel htmlFor="goal-name">Nama target</FieldLabel>
        <TextField
          id="goal-name"
          value={name}
          onChangeText={setName}
          maxLength={100}
          placeholder="Contoh: Dana darurat, uang sekolah"
        />
      </YStack>
      <YStack gap="$1">
        <FieldLabel htmlFor="goal-target">Jumlah yang ingin dikumpulkan (Rp)</FieldLabel>
        <RupiahInput id="goal-target" value={target} onChangeValue={setTarget} />
      </YStack>
      <YStack gap="$1">
        <FieldLabel htmlFor="goal-date">Tanggal target (opsional)</FieldLabel>
        <TextField
          id="goal-date"
          keyboardType="number-pad"
          value={dateText}
          onChangeText={(text) => setDateText(formatDateInput(text))}
          placeholder="Tanggal/bulan/tahun"
        />
        {date && dateValid ? (
          <Meta>{`Tercapai paling lambat ${formatDateID(fromDateOnly(date).toISOString())}.`}</Meta>
        ) : dateText.length === 10 ? (
          <Meta color="$peringatan">Isi tanggal yang ada di kalender dan setelah hari ini.</Meta>
        ) : (
          <Meta>Contoh: 31/12/2027</Meta>
        )}
      </YStack>
      <YStack gap="$1">
        <FieldLabel htmlFor="goal-commitment">Disisihkan setiap gajian (Rp)</FieldLabel>
        <RupiahInput id="goal-commitment" value={commitment} onChangeValue={setCommitment} />
        <Meta>
          Jumlah ini dikurangkan dari angka aman belanja sampai kamu menyetornya dari akun belanja.
          Kalau kosong, tidak ada yang disisihkan untuk target ini.
        </Meta>
      </YStack>
      {createGoal.isError ? (
        <ErrorBanner>Target belum tersimpan. Periksa isiannya, lalu coba lagi.</ErrorBanner>
      ) : null}
      <XStack gap="$2">
        <SecondaryButton flex={1} onPress={onClose}>
          <ButtonLabel color="$terjagaTua">Batal</ButtonLabel>
        </SecondaryButton>
        <PrimaryButton
          flex={1}
          disabled={!canSave}
          opacity={canSave ? 1 : 0.5}
          accessibilityState={{ disabled: !canSave }}
          onPress={handleSave}
        >
          <ButtonLabel color="$putih">{createGoal.isPending ? 'Menyimpan...' : 'Simpan target'}</ButtonLabel>
        </PrimaryButton>
      </XStack>
    </YStack>
  )
}
