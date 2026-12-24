import { useState } from 'react'
import { XStack, YStack } from 'tamagui'
import { AppScreen } from '../../src/components/AppScreen'
import { ProgressBar } from '../../src/components/ProgressBar'
import { Amount, Body, ButtonLabel, Meta, PrimaryButton, SecondaryButton } from '../../src/components/primitives'
import { EmptyState, ErrorState, SkeletonRows } from '../../src/components/states'
import { ArchiveGoal } from '../../src/goals/ArchiveGoal'
import { ContributionForm } from '../../src/goals/ContributionForm'
import { GoalForm } from '../../src/goals/GoalForm'
import { useGoals } from '../../src/goals/useGoals'
import { useDashboard } from '../../src/dashboard/useDashboard'
import { formatDateID, fromDateOnly } from '../../src/format/date'
import { formatRupiah } from '../../src/format/money'

function GoalCard({
  goal,
  contributed,
  progressPercent,
}: {
  goal: { id: string; name: string; target_amount: number; target_date?: string; monthly_commitment: number }
  contributed: number
  progressPercent: number
}) {
  const [isAdding, setIsAdding] = useState(false)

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
        {goal.monthly_commitment > 0 ? (
          <Meta>{`Komitmen ${formatRupiah(goal.monthly_commitment)} setiap gajian`}</Meta>
        ) : null}
      </YStack>

      {isAdding ? (
        <ContributionForm goalId={goal.id} onClose={() => setIsAdding(false)} />
      ) : (
        <YStack>
          <SecondaryButton
            onPress={() => setIsAdding(true)}
            accessibilityLabel={`Tambah dana ke ${goal.name}`}
          >
            <ButtonLabel color="$terjagaTua">Tambah dana</ButtonLabel>
          </SecondaryButton>
          <ArchiveGoal goal={goal} contributed={contributed} />
        </YStack>
      )}
    </YStack>
  )
}

export default function GoalsScreen() {
  const [creating, setCreating] = useState(false)
  const goals = useGoals()
  const dashboard = useDashboard()
  const progressByGoalId = new Map(
    (dashboard.data?.goals ?? []).map((progress) => [progress.goal_id, progress]),
  )

  if (creating) {
    return (
      <AppScreen title="Target tabungan" gap="$5">
        <GoalForm onClose={() => setCreating(false)} />
      </AppScreen>
    )
  }

  return (
    <AppScreen title="Target tabungan" paddingTop={8}>
      {goals.data && dashboard.data ? (
        goals.data.length > 0 ? (
          <>
            {goals.data.map((goal) => (
              <GoalCard
                key={goal.id}
                goal={goal}
                contributed={progressByGoalId.get(goal.id)?.contributed ?? 0}
                progressPercent={progressByGoalId.get(goal.id)?.progress_percent ?? 0}
              />
            ))}
            <PrimaryButton marginTop="$3" onPress={() => setCreating(true)}>
              <ButtonLabel color="$putih">Tambah target</ButtonLabel>
            </PrimaryButton>
          </>
        ) : (
          <EmptyState
            title="Belum ada target tabungan"
            body="Dana yang kamu setor ke target tidak lagi dihitung sebagai uang belanja."
            action="Tambah target"
            onAction={() => setCreating(true)}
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
