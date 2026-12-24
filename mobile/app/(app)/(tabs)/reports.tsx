import { useRouter } from 'expo-router'
import { View, XStack, YStack } from 'tamagui'
import { TabHeader } from '../../../src/components/AppHeader'
import { AppScreen } from '../../../src/components/AppScreen'
import { ProgressBar } from '../../../src/components/ProgressBar'
import { Amount, Body, Meta, SectionHeading } from '../../../src/components/primitives'
import { EmptyState, ErrorState, SkeletonRows } from '../../../src/components/states'
import { formatMonthLongID } from '../../../src/format/date'
import { formatRupiah } from '../../../src/format/money'
import { CashFlowChart } from '../../../src/reports/CashFlowChart'
import { currentMonthRange, monthSeries, trailingMonthsRange } from '../../../src/reports/monthSeries'
import { useCashFlowReport } from '../../../src/reports/useCashFlowReport'
import { useToday } from '../../../src/time/today'

const CHART_MONTHS = 6

export default function ReportsScreen() {
  const router = useRouter()
  const now = useToday()
  const history = useCashFlowReport({ ...trailingMonthsRange(now, CHART_MONTHS), groupBy: 'month' })
  // The history call's category_breakdown covers all six months; the footer
  // totals and the category list are about the current month only.
  const currentMonth = useCashFlowReport(currentMonthRange(now))

  const isLoading = history.isLoading || currentMonth.isLoading
  const isError = !history.data || !currentMonth.data
  const current = currentMonth.data
  const { months, income, expenses } = monthSeries(history.data?.trend ?? [], now, CHART_MONTHS)

  const hasHistory = [...income, ...expenses].some((value) => value > 0)
  const net = current?.net_cash_flow ?? 0

  const categories = current?.category_breakdown ?? []
  const maxCategoryAmount = Math.max(1, ...categories.map((category) => category.amount))

  return (
    <AppScreen gap="$6">
      <TabHeader title="Laporan" />
      {isLoading ? (
        <SkeletonRows rows={5} />
      ) : isError ? (
        <ErrorState
          what="laporan"
          onRetry={() => {
            void history.refetch()
            void currentMonth.refetch()
          }}
          retrying={history.isFetching || currentMonth.isFetching}
        />
      ) : !hasHistory ? (
        <EmptyState
          title="Belum ada yang bisa dilaporkan"
          body="Laporan terisi setelah kamu mencatat transaksi."
          action="Catat transaksi"
          onAction={() => router.push('/(app)/(tabs)/transactions')}
        />
      ) : (
        <>
          <YStack gap="$3">
            <YStack>
              <Meta>{`Arus kas bersih ${formatMonthLongID(now)}`}</Meta>
              <Amount size="xl" color={net >= 0 ? '$tinta' : '$peringatan'}>
                {formatRupiah(net)}
              </Amount>
            </YStack>
            <XStack gap="$5">
              <SeriesTotal label="Pemasukan" color="$terjaga" amount={current?.income ?? 0} />
              <SeriesTotal label="Pengeluaran" color="$leluasa" amount={current?.expenses ?? 0} />
            </XStack>
          </YStack>

          <YStack gap="$3">
            <SectionHeading>Enam bulan terakhir</SectionHeading>
            <CashFlowChart months={months} income={income} expenses={expenses} />
          </YStack>

          <YStack gap="$2">
            <SectionHeading>Pengeluaran per kategori bulan ini</SectionHeading>
            {categories.length > 0 ? (
              <YStack>
                {categories.map((category) => (
                  <YStack
                    key={category.category_id}
                    paddingVertical={14}
                    borderTopWidth={1}
                    borderTopColor="$hairline"
                    gap="$2"
                  >
                    <XStack justifyContent="space-between" gap="$3">
                      <Body flex={1}>{category.name}</Body>
                      <Amount>{formatRupiah(category.amount)}</Amount>
                    </XStack>
                    <ProgressBar pct={(category.amount / maxCategoryAmount) * 100} fill="$terjaga" />
                  </YStack>
                ))}
              </YStack>
            ) : (
              <Meta>Belum ada pengeluaran bulan ini.</Meta>
            )}
          </YStack>
        </>
      )}
    </AppScreen>
  )
}

function SeriesTotal({ label, color, amount }: { label: string; color: string; amount: number }) {
  return (
    <YStack flex={1}>
      <XStack alignItems="center" gap={6}>
        <View width={10} height={10} borderRadius={2} backgroundColor={color} />
        <Meta>{label}</Meta>
      </XStack>
      <Amount>{formatRupiah(amount)}</Amount>
    </YStack>
  )
}
