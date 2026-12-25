import { YStack } from 'tamagui'
import type { components } from '../api/client'
import { ConfirmAction } from '../components/ConfirmAction'
import { ErrorBanner } from '../components/ErrorBanner'
import { ButtonLabel, Meta, SecondaryButton } from '../components/primitives'
import { formatRupiah } from '../format/money'
import { useBufferRelease } from './useBufferRelease'

type SafeToSpend = components['schemas']['SafeToSpend']

/** Lets the user spend the buffer until payday, and undo that. */
export function BufferRelease({ data, payday }: { data: SafeToSpend; payday: string }) {
  const change = useBufferRelease()

  if (data.buffer_released) {
    return (
      <YStack gap="$2">
        <Meta>
          {`Cadanganmu sedang dilepas dan ikut dihitung aman belanja. Mulai gajian ${payday}, cadangan disisihkan lagi. Kalau disisihkan sekarang, angka aman belanja turun.`}
        </Meta>
        {change.error ? (
          <ErrorBanner>
            {change.error.outcomeUnknown
              ? 'Belum ada jawaban dari server. Coba lagi.'
              : 'Cadangan belum disisihkan lagi. Coba lagi.'}
          </ErrorBanner>
        ) : null}
        <SecondaryButton
          disabled={change.isPending}
          opacity={change.isPending ? 0.5 : 1}
          onPress={() => change.mutate(false)}
        >
          <ButtonLabel color="$terjagaTua">
            {change.isPending ? 'Memproses...' : 'Sisihkan cadangan lagi'}
          </ButtonLabel>
        </SecondaryButton>
      </YStack>
    )
  }
  // An API without this feature leaves the field out.
  if (data.buffer_released !== false || data.minimum_buffer <= 0) return null
  return (
    <ConfirmAction
      label="Lepas cadangan"
      accessibilityLabel="Lepas cadangan sampai gajian"
      consequence={`Angka aman sampai gajian naik ${formatRupiah(data.minimum_buffer)}, dan tidak ada lagi cadangan untuk kejadian tak terduga. Berlaku sampai gajian ${payday}; setelah itu cadangan disisihkan lagi. Kamu bisa membatalkannya kapan saja.`}
      pending={change.isPending}
      error={change.error}
      onConfirm={() => change.mutate(true)}
      onCancel={change.reset}
    />
  )
}
