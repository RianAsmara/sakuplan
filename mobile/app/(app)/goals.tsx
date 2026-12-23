import { useState } from 'react'
import { XStack, YStack } from 'tamagui'
import { useAccounts } from '../../src/accounts/useAccounts'
import { moneyErrorMessage } from '../../src/api/errors'
import { AppScreen } from '../../src/components/AppScreen'
import { ErrorBanner } from '../../src/components/ErrorBanner'
import { ProgressBar } from '../../src/components/ProgressBar'
import {
  Amount,
  Body,
  ButtonLabel,
  Chip,
  ChipLabel,
  Meta,
  PrimaryButton,
  SecondaryButton,
} from '../../src/components/primitives'
import { EmptyState, ErrorState, SkeletonRows } from '../../src/components/states'
import { RupiahInput } from '../../src/components/RupiahInput'
import { useContributeToGoal } from '../../src/goals/useContributeToGoal'
import { useGoals } from '../../src/goals/useGoals'
import { useDashboard } from '../../src/dashboard/useDashboard'
import { formatDateID, fromDateOnly } from '../../src/format/date'
import { formatRupiah } from '../../src/format/money'

function GoalCard({
  goal,
  contributed,
  progressPercent,
}: {
  goal: { id: string; name: string; target_amount: number; target_date?: string }
  contributed: number
  progressPercent: number
}) {
  const [isAdding, setIsAdding] = useState(false)
  const [amount, setAmount] = useState(0)
  const [accountId, setAccountId] = useState<string | null>(null)
  const accounts = useAccounts()
  const contribute = useContributeToGoal()

  const canSave = amount > 0 && accountId !== null && !contribute.isPending

  function handleSave() {
    if (!accountId) return
    contribute.mutate(
      { goalId: goal.id, accountId, amount },
      {
        onSuccess: () => {
          setIsAdding(false)
          setAmount(0)
          setAccountId(null)
        },
      },
    )
  }

  return (
    <YStack gap="$3" paddingVertical={18} borderTopWidth={1} borderTopColor="$hairline">
      <YStack gap="$2">
        <XStack justifyContent="space-between" gap="$3">
          <Body flex={1} fontWeight="600">
            {goal.name}
          </Body>
          <Amount color="$leluasaTeks">{`${progressPercent}%`}</Amount>
        </XStack>
        <ProgressBar pct={progressPercent} fill="$leluasa" />
        <Meta>
          {`${formatRupiah(contributed)} dari ${formatRupiah(goal.target_amount)}${
            goal.target_date
              ? `, target ${formatDateID(fromDateOnly(goal.target_date).toISOString())}`
              : ''
          }`}
        </Meta>
      </YStack>

      {isAdding ? (
        <YStack gap="$3">
          <RupiahInput
            value={amount}
            onChangeValue={setAmount}
            accessibilityLabel="Jumlah dana"
            placeholder="Jumlah (Rp)"
          />
          <XStack gap="$2" flexWrap="wrap">
            {(accounts.data ?? []).map((account) => (
              <Chip
                key={account.id}
                selected={accountId === account.id}
                hitSlop={4}
                accessibilityRole="radio"
                accessibilityState={{ checked: accountId === account.id }}
                onPress={() => setAccountId(account.id)}
              >
                <ChipLabel selected={accountId === account.id}>{account.name}</ChipLabel>
              </Chip>
            ))}
          </XStack>
          {contribute.isError ? (
            <ErrorBanner>
              {moneyErrorMessage(contribute.error, 'Dana belum ditambahkan. Periksa isiannya, lalu coba lagi.')}
            </ErrorBanner>
          ) : null}
          <XStack gap="$2">
            <SecondaryButton flex={1} onPress={() => setIsAdding(false)}>
              <ButtonLabel color="$terjagaTua">Batal</ButtonLabel>
            </SecondaryButton>
            <PrimaryButton
              flex={1}
              disabled={!canSave}
              opacity={canSave ? 1 : 0.5}
              onPress={handleSave}
            >
              <ButtonLabel color="$putih">{contribute.isPending ? 'Menyimpan...' : 'Simpan'}</ButtonLabel>
            </PrimaryButton>
          </XStack>
        </YStack>
      ) : (
        <SecondaryButton
          onPress={() => setIsAdding(true)}
          accessibilityLabel={`Tambah dana ke ${goal.name}`}
        >
          <ButtonLabel color="$terjagaTua">Tambah dana</ButtonLabel>
        </SecondaryButton>
      )}
    </YStack>
  )
}

export default function GoalsScreen() {
  const goals = useGoals()
  const dashboard = useDashboard()
  const progressByGoalId = new Map(
    (dashboard.data?.goals ?? []).map((progress) => [progress.goal_id, progress]),
  )

  return (
    <AppScreen title="Target tabungan" paddingTop={8}>
      {goals.data && dashboard.data ? (
        goals.data.length > 0 ? (
          goals.data.map((goal) => (
            <GoalCard
              key={goal.id}
              goal={goal}
              contributed={progressByGoalId.get(goal.id)?.contributed ?? 0}
              progressPercent={progressByGoalId.get(goal.id)?.progress_percent ?? 0}
            />
          ))
        ) : (
          <EmptyState
            title="Belum ada target tabungan"
            body="Dana yang kamu setor ke target tidak lagi dihitung sebagai uang belanja."
          />
        )
      ) : goals.isError || dashboard.isError ? (
        <ErrorState
          what="target tabungan"
          onRetry={() => {
            void goals.refetch()
            void dashboard.refetch()
          }}
          retrying={goals.isFetching || dashboard.isFetching}
        />
      ) : (
        <SkeletonRows />
      )}
    </AppScreen>
  )
}
