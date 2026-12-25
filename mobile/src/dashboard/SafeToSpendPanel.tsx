import { useRouter } from 'expo-router'
import { View, XStack, YStack } from 'tamagui'
import { Amount, BodyS, Meta } from '../components/primitives'
import { formatRupiah } from '../format/money'
import type { components } from '../api/client'

type SafeToSpend = components['schemas']['SafeToSpend']

export function paydayLabel(days: number): string {
  if (days <= 0) return 'Gajian hari ini'
  return days === 1 ? 'Gajian besok' : `${days} hari lagi gajian`
}

/** The panel of Beranda: the daily average until payday, and where the balance goes. */
export function SafeToSpendPanel({
  daily,
  untilPayday,
  daysUntilPayday,
  breakdown,
}: {
  daily: number
  untilPayday: number
  daysUntilPayday: number
  breakdown: SafeToSpend | undefined
}) {
  const router = useRouter()
  const short = untilPayday < 0

  return (
    <YStack
      gap={18}
      pressStyle={{ opacity: 0.85 }}
      onPress={() => router.push('/(app)/safe-to-spend')}
      accessibilityRole="button"
      accessibilityHint="Membuka rincian perhitungan"
    >
      <YStack>
        <BodyS color="$terjagaTeks">
          {short ? 'Kurang sampai gajian' : 'Rata-rata aman per hari'}
        </BodyS>
        <Amount size="hero" color="$putih" marginTop={2}>
          {formatRupiah(short ? -untilPayday : daily)}
        </Amount>
        <BodyS color="$terjagaTeks" marginTop={4}>
          {short
            ? `Saldo lebih kecil dari uang yang harus disisihkan. ${paydayLabel(daysUntilPayday)}.`
            : `${formatRupiah(untilPayday)} untuk semua hari sampai gajian. ${paydayLabel(daysUntilPayday)}.`}
        </BodyS>
        {breakdown?.buffer_released ? (
          <BodyS color="$terjagaTeks">Termasuk cadangan yang kamu lepas.</BodyS>
        ) : null}
      </YStack>
      {breakdown && !short && breakdown.liquid_balance > 0 ? <Split data={breakdown} /> : null}
    </YStack>
  )
}

function Split({ data }: { data: SafeToSpend }) {
  const parts = [
    { label: 'Tagihan', amount: data.upcoming_bills, color: '$porsiTagihan' },
    {
      label: 'Tabungan, cadangan',
      amount: data.remaining_savings_commitment + data.minimum_buffer,
      color: '$porsiTabungan',
    },
    { label: 'Aman', amount: data.until_payday, color: '$putih' },
  ]
  return (
    <YStack gap={10}>
      <XStack height={10} borderRadius={5} overflow="hidden" gap={2}>
        {parts
          .filter((part) => part.amount > 0)
          .map((part) => (
            <View
              key={part.label}
              flexGrow={part.amount / data.liquid_balance}
              flexBasis={0}
              minWidth={4}
              backgroundColor={part.color}
            />
          ))}
      </XStack>
      <XStack gap={12} justifyContent="space-between">
        {parts.map((part) => (
          <YStack key={part.label} flexShrink={1}>
            <XStack alignItems="center" gap={6}>
              <View width={8} height={8} borderRadius={2} backgroundColor={part.color} />
              <Meta color="$terjagaTeks" numberOfLines={1} flexShrink={1}>
                {part.label}
              </Meta>
            </XStack>
            <Amount size="s" color="$putih">
              {formatRupiah(part.amount)}
            </Amount>
          </YStack>
        ))}
      </XStack>
    </YStack>
  )
}
