import { useRouter } from 'expo-router'
import { YStack } from 'tamagui'
import { Body, ButtonLabel, Meta, SecondaryButton } from '../components/primitives'
import { ErrorState } from '../components/states'
import { useBills } from './useBills'

/** Says next to a safe-to-spend figure that it accounts for no bills, when that is so. */
export function NoBillsNote() {
  const router = useRouter()
  const bills = useBills()
  if (!bills.data) {
    return bills.isError ? (
      <YStack>
        <Meta>Daftar tagihan belum bisa dimuat, jadi belum pasti semua tagihanmu sudah dicatat.</Meta>
        <ErrorState what="tagihan" onRetry={() => void bills.refetch()} retrying={bills.isFetching} />
      </YStack>
    ) : null
  }
  if (bills.data.length > 0) return null
  return (
    <YStack gap="$3">
      <YStack gap="$1">
        <Body fontWeight="600">Belum ada tagihan aktif</Body>
        <Meta>
          Angka aman belanja belum memperhitungkan tagihan apa pun. Masukkan sewa, listrik, cicilan, dan
          tagihan lain supaya uangnya disisihkan.
        </Meta>
      </YStack>
      <SecondaryButton onPress={() => router.push('/(app)/bills')}>
        <ButtonLabel color="$terjagaTua">Masukkan tagihan</ButtonLabel>
      </SecondaryButton>
    </YStack>
  )
}
