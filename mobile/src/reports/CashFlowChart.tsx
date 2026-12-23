import { View, XStack, YStack } from 'tamagui'
import { MetaS } from '../components/primitives'
import { formatRupiah } from '../format/money'

const HEIGHT = 140

/** Income and spending side by side for each month, on one scale from zero. */
export function CashFlowChart({
  months,
  income,
  expenses,
}: {
  months: string[]
  income: number[]
  expenses: number[]
}) {
  const max = Math.max(1, ...income, ...expenses)
  const height = (value: number) => (value > 0 ? Math.max(2, (value / max) * HEIGHT) : 0)

  return (
    <YStack gap="$2">
      <MetaS>{`Tertinggi ${formatRupiah(max)}`}</MetaS>
      <XStack
        height={HEIGHT}
        alignItems="flex-end"
        borderBottomWidth={1}
        borderBottomColor="$garis"
      >
        {months.map((month, index) => (
          <XStack
            key={`${month}-${index}`}
            flex={1}
            height="100%"
            gap={2}
            alignItems="flex-end"
            justifyContent="center"
            accessible
            accessibilityLabel={`${month}: pemasukan ${formatRupiah(income[index])}, pengeluaran ${formatRupiah(expenses[index])}`}
          >
            <View
              width={14}
              height={height(income[index])}
              backgroundColor="$terjaga"
              borderTopLeftRadius={3}
              borderTopRightRadius={3}
            />
            <View
              width={14}
              height={height(expenses[index])}
              backgroundColor="$leluasa"
              borderTopLeftRadius={3}
              borderTopRightRadius={3}
            />
          </XStack>
        ))}
      </XStack>
      <XStack accessibilityElementsHidden importantForAccessibility="no-hide-descendants">
        {months.map((month, index) => (
          <MetaS key={`${month}-${index}`} flex={1} textAlign="center">
            {month}
          </MetaS>
        ))}
      </XStack>
    </YStack>
  )
}
