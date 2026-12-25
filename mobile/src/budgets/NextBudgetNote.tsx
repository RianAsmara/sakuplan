import { useRouter } from 'expo-router'
import { YStack } from 'tamagui'
import { Body, ButtonLabel, SecondaryButton, SectionHeading } from '../components/primitives'
import { budgetPeriodLabel } from './budgetPeriodRange'
import { useActiveBudget } from './useActiveBudget'
import { useNextBudget } from './useNextBudget'

/** Offers the new cycle once the last budget has ended. Nothing is created without the user. */
export function NextBudgetNote() {
  const router = useRouter()
  const active = useActiveBudget()
  const next = useNextBudget('home', active.data === null)
  if (active.data !== null || !next.data?.previous_end) return null
  return (
    <YStack gap="$2">
      <SectionHeading>Anggaran lalu sudah selesai</SectionHeading>
      <Body>{`Usulan untuk ${budgetPeriodLabel(next.data)} sudah siap diperiksa.`}</Body>
      <SecondaryButton onPress={() => router.push('/(app)/(tabs)/budgets')}>
        <ButtonLabel color="$terjagaTua">Siapkan anggaran baru</ButtonLabel>
      </SecondaryButton>
    </YStack>
  )
}
