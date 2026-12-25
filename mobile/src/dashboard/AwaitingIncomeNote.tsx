import { useRouter } from 'expo-router'
import { YStack } from 'tamagui'
import { Body, ButtonLabel, Meta, SecondaryButton } from '../components/primitives'

/** Show while the API says `awaiting_income`: payday has come, but no income is recorded. */
export function AwaitingIncomeNote() {
  const router = useRouter()
  return (
    <YStack gap="$3">
      <YStack gap="$1">
        <Body fontWeight="600">Gajimu belum tercatat</Body>
        <Meta>
          Angka aman belanja sudah dihitung sampai gajian berikutnya, jadi masih rendah sampai gajimu dicatat.
        </Meta>
      </YStack>
      <SecondaryButton
        onPress={() => router.push({ pathname: '/(app)/(tabs)/transactions', params: { catat: 'income' } })}
      >
        <ButtonLabel color="$terjagaTua">Catat gaji</ButtonLabel>
      </SecondaryButton>
    </YStack>
  )
}
