import { useMemo, type ReactNode } from 'react'
import { Redirect, useIsFocused, useRouter } from 'expo-router'
import { StatusBar } from 'expo-status-bar'
import { ChevronRight } from '@tamagui/lucide-icons-2'
import { SafeAreaView } from 'react-native-safe-area-context'
import { getTokenValue, ScrollView, View, XStack, YStack } from 'tamagui'
import { useCurrentUser } from '../../../src/auth/useCurrentUser'
import { BillItem } from '../../../src/bills/BillItem'
import { BillPaymentNotice } from '../../../src/bills/BillPaymentNotice'
import { billStatus } from '../../../src/bills/billStatus'
import { NoBillsNote } from '../../../src/bills/NoBillsNote'
import { useBills } from '../../../src/bills/useBills'
import { usePayBill } from '../../../src/bills/usePayBill'
import { budgetPeriodLabel, budgetPeriodRange } from '../../../src/budgets/budgetPeriodRange'
import { useActiveBudget } from '../../../src/budgets/useActiveBudget'
import { NextBudgetNote } from '../../../src/budgets/NextBudgetNote'
import { useSafeToSpend } from '../../../src/budgets/useSafeToSpend'
import { FigureNotices } from '../../../src/components/FigureNotices'
import { ProgressBar } from '../../../src/components/ProgressBar'
import {
  Amount,
  Body,
  LedgerRow,
  Meta,
  Screen,
  SectionHeading,
  Wordmark,
} from '../../../src/components/primitives'
import { ErrorState, SkeletonRows } from '../../../src/components/states'
import { AwaitingIncomeNote } from '../../../src/dashboard/AwaitingIncomeNote'
import { SafeToSpendPanel } from '../../../src/dashboard/SafeToSpendPanel'
import { useDashboard } from '../../../src/dashboard/useDashboard'
import { UpdateNotice } from '../../../src/updates/UpdateNotice'
import { formatMonthYearID } from '../../../src/format/date'
import { formatRupiah } from '../../../src/format/money'
import { NotificationIcon } from '../../../src/icons/src'
import { useUnreadCount } from '../../../src/notifications/useUnreadCount'
import { currentMonthRange } from '../../../src/reports/monthSeries'
import { useCashFlowReport } from '../../../src/reports/useCashFlowReport'
import { promotedSuggestionCount } from '../../../src/suggestions/suggestionDisplay'
import { useBudgetSuggestions } from '../../../src/suggestions/useBudgetSuggestions'
import { useToday } from '../../../src/time/today'

export default function HomeScreen() {
  const focused = useIsFocused()
  const dashboard = useDashboard()
  const safeToSpend = useSafeToSpend()
  const data = dashboard.data
  const { data: user } = useCurrentUser()
  if (user?.onboarding_status === 'pending') return <Redirect href="/(app)/onboarding" />

  return (
    <SafeAreaView
      style={{ flex: 1, backgroundColor: getTokenValue('$terjagaTua', 'color') }}
      edges={['top']}
    >
      {focused ? <StatusBar style="light" /> : null}
      <ScrollView flex={1} backgroundColor="$kertas" bounces={false} overScrollMode="never">
        <YStack
          backgroundColor="$terjagaTua"
          paddingHorizontal={20}
          paddingTop={8}
          paddingBottom={24}
          gap={20}
          $gtSm={{ paddingHorizontal: 24 }}
        >
          <TopRow />
          {data ? (
            <SafeToSpendPanel
              daily={data.safe_to_spend_today}
              untilPayday={data.safe_to_spend_until_payday}
              daysUntilPayday={data.days_until_payday}
              breakdown={safeToSpend.data}
            />
          ) : (
            <View height={96} />
          )}
        </YStack>

        <Screen gap="$7" paddingTop={24}>
          <FigureNotices />
          <UpdateNotice />
          {data ? (
            <>
              {data.awaiting_income ? <AwaitingIncomeNote /> : null}
              <NextBudgetNote />
              <DueBills />
              <NoBillsNote />
              <OverBudget />
              <MonthSummary balance={data.liquid_balance} />
              <TopGoal goals={data.goals} />
              <TopCategories categories={data.top_categories} />
              <Suggestions />
            </>
          ) : dashboard.isError ? (
            <ErrorState
              what="ringkasan"
              onRetry={() => void dashboard.refetch()}
              retrying={dashboard.isFetching}
            />
          ) : (
            <SkeletonRows rows={5} />
          )}
        </Screen>
      </ScrollView>
    </SafeAreaView>
  )
}

function TopRow() {
  const router = useRouter()
  const { data: user } = useCurrentUser()
  const unread = useUnreadCount().data ?? 0
  const initial = user?.display_name?.trim()?.[0]?.toUpperCase() ?? ''

  return (
    <XStack justifyContent="space-between" alignItems="center">
      <Wordmark color="$putih">SakuPlan</Wordmark>
      <XStack alignItems="center" gap={4} marginRight={-6}>
        <XStack
          width={48}
          height={48}
          alignItems="center"
          justifyContent="center"
          pressStyle={{ opacity: 0.6 }}
          onPress={() => router.push('/(app)/notifications')}
          accessibilityRole="button"
          accessibilityLabel={unread > 0 ? `Notifikasi, ${unread} belum dibaca` : 'Notifikasi'}
        >
          <NotificationIcon size={24} color={getTokenValue('$putih', 'color')} />
          {unread > 0 ? (
            <View
              position="absolute"
              top={11}
              right={11}
              width={10}
              height={10}
              borderRadius={5}
              backgroundColor="$leluasa"
              borderWidth={2}
              borderColor="$terjagaTua"
            />
          ) : null}
        </XStack>
        <XStack
          width={48}
          height={48}
          alignItems="center"
          justifyContent="center"
          pressStyle={{ opacity: 0.6 }}
          onPress={() => router.push('/(app)/profile')}
          accessibilityRole="button"
          accessibilityLabel="Profil"
        >
          <View
            width={36}
            height={36}
            borderRadius={18}
            backgroundColor="$terjagaMuda"
            alignItems="center"
            justifyContent="center"
          >
            <Body fontWeight="700" color="$terjagaTua">
              {initial}
            </Body>
          </View>
        </XStack>
      </XStack>
    </XStack>
  )
}

function DueBills() {
  const bills = useBills()
  const payment = usePayBill()
  const now = useToday()
  const due = (bills.data ?? [])
    .map((bill) => ({ bill, status: billStatus(bill.next_due_date, now) }))
    .filter(({ status }) => status.needsAttention)
    .sort((a, b) => (a.bill.next_due_date ?? '').localeCompare(b.bill.next_due_date ?? ''))

  if (due.length === 0 && !payment.lastPaid && !payment.payError && !payment.unclearName) return null

  return (
    <YStack gap="$2">
      <SectionHeading>Perlu dibayar</SectionHeading>
      <BillPaymentNotice payment={payment} />
      {due.map(({ bill, status }) => (
        <BillItem
          key={bill.id}
          bill={bill}
          status={status}
          paying={payment.payingId === bill.id}
          disabled={payment.busy}
          onPay={() => payment.pay(bill)}
        />
      ))}
    </YStack>
  )
}

function OverBudget() {
  const router = useRouter()
  const activeBudget = useActiveBudget()
  const cashFlow = useCashFlowReport(budgetPeriodRange(activeBudget.data, useToday()))
  const over = (cashFlow.data?.budget_vs_actual ?? []).filter((line) => line.actual > line.budgeted)
  const failed = [activeBudget, cashFlow].filter((query) => query.isError && query.data === undefined)
  if (failed.length > 0 && activeBudget.data !== null) {
    return (
      <ErrorState
        what="pemakaian anggaran"
        onRetry={() => failed.forEach((query) => void query.refetch())}
        retrying={failed.some((query) => query.isFetching)}
      />
    )
  }
  if (!activeBudget.data || over.length === 0) return null

  return (
    <YStack gap="$2">
      <SectionHeading>Melebihi anggaran</SectionHeading>
      <YStack>
        {over.map((line) => (
          <LinkRow
            key={line.category_id}
            title={line.name}
            detail={`${formatRupiah(line.actual)} dari ${formatRupiah(line.budgeted)}`}
            trailing={
              <Amount color="$peringatan">{`+${formatRupiah(line.actual - line.budgeted)}`}</Amount>
            }
            onPress={() => router.push('/(app)/(tabs)/budgets')}
          />
        ))}
      </YStack>
    </YStack>
  )
}

function MonthSummary({ balance }: { balance: number }) {
  const router = useRouter()
  // Not `budget_used`: that covers the active budget only, and is 0 without one.
  const month = useCashFlowReport(currentMonthRange(useToday()))
  return (
    <YStack>
      <LinkRow
        title="Saldo tersedia"
        trailing={<Amount>{formatRupiah(balance)}</Amount>}
        onPress={() => router.push('/(app)/accounts')}
      />
      <LinkRow
        title="Pengeluaran bulan ini"
        detail={month.isError && !month.data ? 'Belum bisa dimuat' : undefined}
        trailing={month.data ? <Amount>{formatRupiah(month.data.expenses)}</Amount> : undefined}
        onPress={() => router.push('/(app)/(tabs)/transactions')}
      />
    </YStack>
  )
}

type Dashboard = NonNullable<ReturnType<typeof useDashboard>['data']>

function TopGoal({ goals }: { goals: Dashboard['goals'] }) {
  const router = useRouter()
  const goal = useMemo(
    () => [...goals].sort((a, b) => b.progress_percent - a.progress_percent)[0],
    [goals],
  )
  if (!goal) return null

  return (
    <YStack
      gap="$2"
      pressStyle={{ opacity: 0.6 }}
      onPress={() => router.push('/(app)/goals')}
      accessibilityRole="button"
    >
      <SectionHeading>Target tabungan</SectionHeading>
      <XStack justifyContent="space-between" gap="$3">
        <Body flex={1}>{goal.name}</Body>
        <Amount color="$leluasaTeks">{`${goal.progress_percent}%`}</Amount>
      </XStack>
      <ProgressBar pct={goal.progress_percent} fill="$leluasa" />
      <Meta>{`${formatRupiah(goal.contributed)} dari ${formatRupiah(goal.target_amount)}`}</Meta>
    </YStack>
  )
}

function TopCategories({ categories }: { categories: Dashboard['top_categories'] }) {
  const top = [...categories].sort((a, b) => b.amount - a.amount).slice(0, 3)
  const today = useToday()
  const { data: budget, isError } = useActiveBudget()
  if (top.length === 0) return null
  // The API counts the active budget's period, or the calendar month without one.
  const period = budget
    ? `Periode anggaran ${budgetPeriodLabel(budget)}`
    : budget === null
      ? `Bulan ${formatMonthYearID(today)}`
      : isError
        ? 'Periodenya belum bisa dimuat'
        : null
  return (
    <YStack gap="$2">
      <YStack>
        <SectionHeading>Pengeluaran terbesar</SectionHeading>
        {period ? <Meta>{period}</Meta> : null}
      </YStack>
      <YStack>
        {top.map((category) => (
          <LedgerRow key={category.category_id} pv={14} gap="$3">
            <Body flex={1}>{category.name}</Body>
            <Amount>{formatRupiah(category.amount)}</Amount>
          </LedgerRow>
        ))}
      </YStack>
    </YStack>
  )
}

function Suggestions() {
  const router = useRouter()
  const { data: user } = useCurrentUser()
  const suggestions = useBudgetSuggestions()
  const count = promotedSuggestionCount(suggestions.data?.length, user?.ai_consent)
  if (count === 0) return null
  return (
    <LinkRow
      title={`${count} usulan anggaran`}
      detail="Dihitung dari catatanmu, menunggu keputusanmu"
      onPress={() => router.push('/(app)/ai-review')}
    />
  )
}

function LinkRow({
  title,
  detail,
  trailing,
  onPress,
}: {
  title: string
  detail?: string
  trailing?: ReactNode
  onPress: () => void
}) {
  return (
    <LedgerRow
      pv={14}
      gap="$2"
      pressStyle={{ opacity: 0.6 }}
      onPress={onPress}
      accessibilityRole="button"
    >
      <YStack flex={1}>
        <Body>{title}</Body>
        {detail ? <Meta>{detail}</Meta> : null}
      </YStack>
      {trailing}
      <ChevronRight size={18} color="$kulit" />
    </LedgerRow>
  )
}
