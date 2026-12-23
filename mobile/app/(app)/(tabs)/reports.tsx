import { SafeAreaView } from 'react-native-safe-area-context'
import { ScrollView, Spinner, XStack, YStack, View } from 'tamagui'
import { TabHeader } from '../../../src/components/AppHeader'
import { PocketCard } from '../../../src/components/PocketCard'
import { ProgressBar } from '../../../src/components/ProgressBar'
import { Amount, Body, Meta, MetaS, Screen, SectionHeading } from '../../../src/components/primitives'
import { formatMonthLongID } from '../../../src/format/date'
import { formatRupiah } from '../../../src/format/money'
import { CashFlowChart } from '../../../src/reports/CashFlowChart'
import { currentMonthRange, monthSeries, trailingMonthsRange } from '../../../src/reports/monthSeries'
import { useCashFlowReport } from '../../../src/reports/useCashFlowReport'

const CHART_MONTHS = 6

export default function ReportsScreen() {
  const now = new Date()
  const history = useCashFlowReport({ ...trailingMonthsRange(now, CHART_MONTHS), groupBy: 'month' })
  // The history call's category_breakdown covers all six months; the footer
  // totals and the category list are about the current month only.
  const currentMonth = useCashFlowReport(currentMonthRange(now))

  const isLoading = history.isLoading || currentMonth.isLoading
  const isError = history.isError || currentMonth.isError
  const current = currentMonth.data
  const { months, income, expenses } = monthSeries(history.data?.trend ?? [], now, CHART_MONTHS)

  const categories = current?.category_breakdown ?? []
  const maxCategoryAmount = Math.max(1, ...categories.map((category) => category.amount))

  return (
    <SafeAreaView style={{ flex: 1, backgroundColor: '#F7F8F4' }} edges={['top']}>
      <ScrollView flex={1} backgroundColor="$kertas">
        <Screen>
          <TabHeader title="Laporan" description="Ringkasan kondisi keuanganmu" />

          {isLoading ? (
            <YStack alignItems="center" paddingTop="$6">
              <Spinner size="large" color="$terjaga" />
            </YStack>
          ) : isError ? (
            <Meta color="$peringatan">Gagal memuat laporan. Coba lagi nanti.</Meta>
          ) : current && current.income === 0 && current.expenses === 0 ? (
            <Meta textAlign="center">Belum ada transaksi bulan ini.</Meta>
          ) : (
            <>
              <PocketCard marginBottom="$6" gap="$3">
                <XStack justifyContent="space-between" alignItems="center">
                  <SectionHeading>Arus kas 6 bulan terakhir</SectionHeading>
                  <Meta>{`${formatMonthLongID(now)} (bulan berjalan)`}</Meta>
                </XStack>

                <CashFlowChart months={months} income={income} expenses={expenses} />

                <XStack gap="$4">
                  <XStack alignItems="center" gap="$1.5">
                    <View width={14} height={2} backgroundColor="$terjaga" />
                    <MetaS>Pemasukan</MetaS>
                  </XStack>
                  <XStack alignItems="center" gap="$1.5">
                    <View width={14} height={2} backgroundColor="$peringatan" />
                    <MetaS>Pengeluaran</MetaS>
                  </XStack>
                </XStack>

                <XStack
                  justifyContent="space-between"
                  borderTopWidth={1}
                  borderTopColor="$kertas"
                  paddingTop="$3"
                >
                  <YStack>
                    <Meta marginBottom="$1">Pemasukan</Meta>
                    <Amount size={14}>{formatRupiah(current?.income ?? 0)}</Amount>
                  </YStack>
                  <YStack>
                    <Meta marginBottom="$1">Pengeluaran</Meta>
                    <Amount size={14}>{formatRupiah(current?.expenses ?? 0)}</Amount>
                  </YStack>
                  <YStack>
                    <Meta marginBottom="$1">Arus kas bersih</Meta>
                    <Amount
                      size={14}
                      color={(current?.net_cash_flow ?? 0) >= 0 ? '$terjaga' : '$peringatan'}
                    >
                      {formatRupiah(current?.net_cash_flow ?? 0)}
                    </Amount>
                  </YStack>
                </XStack>
              </PocketCard>

              {categories.length > 0 ? (
                <YStack>
                  <SectionHeading marginBottom="$2">Pengeluaran per kategori</SectionHeading>
                  {categories.map((category) => (
                    <YStack
                      key={category.category_id}
                      paddingVertical={10}
                      borderTopWidth={1}
                      borderTopColor="$hairline"
                      gap="$1.5"
                    >
                      <XStack justifyContent="space-between">
                        <Body>{category.name}</Body>
                        <Amount size={14}>{formatRupiah(category.amount)}</Amount>
                      </XStack>
                      <ProgressBar
                        pct={(category.amount / maxCategoryAmount) * 100}
                        height={6}
                        fill="$terjaga"
                      />
                    </YStack>
                  ))}
                </YStack>
              ) : null}
            </>
          )}
        </Screen>
      </ScrollView>
    </SafeAreaView>
  )
}
