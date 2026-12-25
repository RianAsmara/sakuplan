import { useId, useMemo, useState } from 'react'
import { useRouter } from 'expo-router'
import { XStack, YStack } from 'tamagui'
import { ApiError } from '../../../src/api/errors'
import type { components } from '../../../src/api/client'
import { useCurrentUser } from '../../../src/auth/useCurrentUser'
import {
  allocationErrorMessage,
  allocationToSave,
  formatAllocationInput,
} from '../../../src/budgets/allocationEdit'
import { computeUnallocated, sumAllocations } from '../../../src/budgets/budgetMath'
import { budgetPeriodLabel, budgetPeriodRange } from '../../../src/budgets/budgetPeriodRange'
import { riskLevelMeta } from '../../../src/budgets/riskLevel'
import { useActiveBudget } from '../../../src/budgets/useActiveBudget'
import { shortfallOf, useCreateAndActivateBudget } from '../../../src/budgets/useCreateAndActivateBudget'
import { useNextBudget, type NextBudget } from '../../../src/budgets/useNextBudget'
import { useCreateBudgetRecommendation } from '../../../src/budgets/useCreateBudgetRecommendation'
import { useSafeToSpend } from '../../../src/budgets/useSafeToSpend'
import { useSetBudgetAllocation } from '../../../src/budgets/useSetBudgetAllocation'
import { useCategories } from '../../../src/categories/useCategories'
import { TabHeader } from '../../../src/components/AppHeader'
import { AppScreen } from '../../../src/components/AppScreen'
import { ErrorBanner } from '../../../src/components/ErrorBanner'
import { ProgressBar } from '../../../src/components/ProgressBar'
import {
  Amount,
  Body,
  ButtonLabel,
  FieldLabel,
  Meta,
  PrimaryButton,
  SecondaryButton,
  SectionHeading,
  SegmentButton,
  SegmentLabel,
} from '../../../src/components/primitives'
import { EmptyState, ErrorState, SkeletonRows } from '../../../src/components/states'
import { RupiahInput } from '../../../src/components/RupiahInput'
import { TextField } from '../../../src/components/TextField'
import { formatDateID, fromDateOnly, noonUTC } from '../../../src/format/date'
import { formatRupiah } from '../../../src/format/money'
import { useCashFlowReport } from '../../../src/reports/useCashFlowReport'
import { promotedSuggestionCount } from '../../../src/suggestions/suggestionDisplay'
import { useBudgetSuggestions } from '../../../src/suggestions/useBudgetSuggestions'
import { useToday } from '../../../src/time/today'

type RecommendationMode = components['schemas']['RecommendationRequest']['mode']

const MODE_LABELS: Record<RecommendationMode, string> = {
  conservative: 'Konservatif',
  balanced: 'Seimbang',
  flexible: 'Fleksibel',
}

function AllocationRow({
  budgetId,
  categoryId,
  name,
  allocated,
  actual,
}: {
  budgetId: string
  categoryId: string
  name: string
  allocated: number
  actual: number
}) {
  const setAllocation = useSetBudgetAllocation()
  // null while the row is idle; otherwise the text in the inline editor.
  const [draft, setDraft] = useState<string | null>(null)

  const over = actual > allocated
  const pct = allocated > 0 ? (actual / allocated) * 100 : actual > 0 ? 100 : 0

  function handleSave() {
    if (draft === null || setAllocation.isPending) return
    const amount = allocationToSave(draft, allocated)
    if (amount === null) {
      setDraft(null)
      setAllocation.reset()
      return
    }
    setAllocation.mutate({ budgetId, categoryId, amount }, { onSuccess: () => setDraft(null) })
  }

  return (
    <YStack gap="$2" paddingVertical={14} borderTopWidth={1} borderTopColor="$hairline">
      <XStack justifyContent="space-between" alignItems="center" gap="$3">
        <YStack flex={1}>
          <Body fontWeight="500">{name}</Body>
          <Meta>{`${formatRupiah(actual)} dari ${formatRupiah(allocated)}`}</Meta>
        </YStack>
        {draft === null ? (
          <SecondaryButton
            minHeight={48}
            accessibilityLabel={`Ubah alokasi ${name}`}
            onPress={() => setDraft(formatAllocationInput(String(allocated)))}
          >
            <ButtonLabel color="$terjagaTua">Ubah</ButtonLabel>
          </SecondaryButton>
        ) : null}
      </XStack>
      <ProgressBar pct={pct} fill={over ? '$peringatan' : '$terjaga'} />
      <Meta color={over ? '$peringatan' : '$kulit'}>
        {over
          ? `Lebih ${formatRupiah(actual - allocated)}`
          : `Sisa ${formatRupiah(allocated - actual)}`}
      </Meta>
      {draft === null ? null : (
        <>
          <XStack gap="$2" alignItems="center">
            <TextField
              flex={1}
              autoFocus
              keyboardType="number-pad"
              value={draft}
              onChangeText={(text) => setDraft(formatAllocationInput(text))}
              onSubmitEditing={handleSave}
              accessibilityLabel={`Alokasi ${name}`}
            />
            <PrimaryButton
              disabled={setAllocation.isPending}
              opacity={setAllocation.isPending ? 0.5 : 1}
              onPress={handleSave}
            >
              <ButtonLabel color="$putih">
                {setAllocation.isPending ? 'Menyimpan...' : 'Simpan'}
              </ButtonLabel>
            </PrimaryButton>
          </XStack>
          {setAllocation.error ? (
            <ErrorBanner>{allocationErrorMessage(setAllocation.error.status)}</ErrorBanner>
          ) : null}
        </>
      )}
    </YStack>
  )
}

function Row({ label, amount, strong }: { label: string; amount: number; strong?: boolean }) {
  return (
    <XStack
      justifyContent="space-between"
      gap="$3"
      paddingVertical={12}
      borderTopWidth={1}
      borderTopColor="$hairline"
    >
      <Body flex={1} fontWeight={strong ? '700' : '400'}>
        {label}
      </Body>
      <Amount color={amount < 0 ? '$peringatan' : '$tinta'}>{formatRupiah(amount)}</Amount>
    </XStack>
  )
}

/** Starts from the proposal of the API, which covers the present payday cycle. */
function BudgetWizard({ next }: { next: NextBudget }) {
  const [step, setStep] = useState<'basics' | 'allocate' | 'review'>('basics')
  const [expectedIncome, setExpectedIncome] = useState(next.expected_income)
  const [typedSavings, setTypedSavings] = useState(next.savings_commitment)
  // Only used while the user has typed no savings of their own.
  const [suggestedSavings, setSuggestedSavings] = useState(0)
  const savingsCommitment = typedSavings > 0 ? typedSavings : suggestedSavings
  const fixedBills = next.fixed_bills
  const [minimumBuffer, setMinimumBuffer] = useState(next.minimum_buffer)
  const [mode, setMode] = useState<RecommendationMode>('balanced')
  const [allocations, setAllocations] = useState<Record<string, number>>(next.allocations)
  const [usedRecommendation, setUsedRecommendation] = useState(false)
  // A draft that was saved but not activated. Editing the figures drops it.
  const [draftId, setDraftId] = useState<string | null>(null)

  const expenseCategories = useCategories('expense')
  const recommend = useCreateBudgetRecommendation()
  const createAndActivate = useCreateAndActivateBudget()

  const unallocated = computeUnallocated({ expectedIncome, fixedBills, savingsCommitment, minimumBuffer, allocations })
  const shortfall = shortfallOf(createAndActivate.error)
  const isConflict =
    createAndActivate.error instanceof ApiError && createAndActivate.error.status === 409

  /** Goes on with the allocations as they are: those of the last period, or none. */
  function fillIn() {
    setSuggestedSavings(0)
    setUsedRecommendation(false)
    recommend.reset()
    setStep('allocate')
  }

  function suggest() {
    recommend.mutate(
      {
        expected_income: expectedIncome,
        fixed_bills: fixedBills,
        debt_payments: 0,
        minimum_buffer: minimumBuffer,
        requested_savings: typedSavings,
        mode,
      },
      {
        onSuccess: (data) => {
          setSuggestedSavings(data.savings_commitment)
          setAllocations(data.allocations)
          setUsedRecommendation(true)
          setStep('allocate')
        },
      },
    )
  }

  function backToEdit() {
    setDraftId(null)
    createAndActivate.reset()
    setStep('allocate')
  }

  function handleSubmit(acknowledgeShortfall: boolean) {
    if (createAndActivate.isPending) return
    createAndActivate.mutate({
      input: {
        start_date: noonUTC(next.start_date),
        end_date: noonUTC(next.end_date),
        expected_income: expectedIncome,
        savings_commitment: savingsCommitment,
        minimum_buffer: minimumBuffer,
        source: usedRecommendation ? 'rule_based' : 'manual',
        allocations,
      },
      draftId,
      acknowledgeShortfall,
      onDraft: setDraftId,
    })
  }

  if (step === 'basics') {
    const ready = expectedIncome > 0
    const copied = next.previous_end !== ''
    return (
      <YStack gap="$5">
        <Body>
          {`Untuk ${budgetPeriodLabel(next)}.${copied ? ' Angkanya disalin dari periode lalu. Tagihan dan target dihitung ulang.' : ''}`}
        </Body>
        <YStack gap="$1">
          <FieldLabel htmlFor="budget-income">Pemasukan periode ini (Rp)</FieldLabel>
          <RupiahInput id="budget-income" value={expectedIncome} onChangeValue={setExpectedIncome} />
        </YStack>
        <YStack gap="$1">
          <FieldLabel htmlFor="budget-savings">Mau ditabung (Rp)</FieldLabel>
          <RupiahInput
            id="budget-savings"
            value={typedSavings}
            onChangeValue={setTypedSavings}
          />
          {next.goals.map((goal) => (
            <Meta key={goal.name}>
              {`${goal.name} perlu ${formatRupiah(goal.amount)}${goal.target_date ? `, targetnya ${formatDateID(fromDateOnly(goal.target_date).toISOString())}` : ''}.`}
            </Meta>
          ))}
        </YStack>
        <YStack gap="$1">
          <FieldLabel htmlFor="budget-buffer">Batas aman minimum (Rp)</FieldLabel>
          <RupiahInput id="budget-buffer" value={minimumBuffer} onChangeValue={setMinimumBuffer} />
          <Meta>Cadangan yang tidak dihitung sebagai uang belanja.</Meta>
        </YStack>
        <YStack gap="$2">
          <FieldLabel htmlFor="budget-mode">Gaya alokasi</FieldLabel>
          <XStack gap="$2">
            {(['conservative', 'balanced', 'flexible'] as RecommendationMode[]).map((option) => (
              <SegmentButton
                key={option}
                selected={mode === option}
                accessibilityRole="radio"
                accessibilityState={{ checked: mode === option }}
                onPress={() => setMode(option)}
              >
                <SegmentLabel selected={mode === option} numberOfLines={1} adjustsFontSizeToFit>
                  {MODE_LABELS[option]}
                </SegmentLabel>
              </SegmentButton>
            ))}
          </XStack>
        </YStack>
        {recommend.isError ? (
          <ErrorBanner>
            Saran belum bisa dihitung. Coba lagi, atau isi sendiri.
          </ErrorBanner>
        ) : null}
        <YStack gap="$2">
          <PrimaryButton
            disabled={!ready || recommend.isPending}
            opacity={ready && !recommend.isPending ? 1 : 0.5}
            onPress={copied ? fillIn : suggest}
          >
            <ButtonLabel color="$putih">
              {recommend.isPending ? 'Menghitung...' : copied ? 'Pakai alokasi periode lalu' : 'Hitung saran alokasi'}
            </ButtonLabel>
          </PrimaryButton>
          <SecondaryButton
            disabled={!ready || recommend.isPending}
            opacity={ready && !recommend.isPending ? 1 : 0.5}
            onPress={copied ? suggest : fillIn}
          >
            <ButtonLabel color="$terjagaTua">{copied ? 'Hitung saran alokasi baru' : 'Isi sendiri'}</ButtonLabel>
          </SecondaryButton>
        </YStack>
      </YStack>
    )
  }

  const recommendation = recommend.data
  const mandatoryShortfall = recommendation?.warnings.includes('MANDATORY_OBLIGATIONS_EXCEED_INCOME')
    ? -recommendation.unallocated
    : 0
  // Figures from a refused activation are newer than the ones loaded at the start.
  const left = shortfall ? -shortfall.shortfall : unallocated
  const bills = shortfall?.fixed_bills ?? fixedBills
  const plan = (
    <YStack>
      <Row label="Pemasukan" amount={expectedIncome} />
      <Row label="Tagihan periode ini" amount={-bills} />
      <Row label="Ditabung" amount={-savingsCommitment} />
      <Row label="Batas aman minimum" amount={-minimumBuffer} />
      <Row label="Alokasi kategori" amount={-sumAllocations(allocations)} />
      <Row label={left < 0 ? 'Kurang' : 'Belum dialokasikan'} amount={left} strong />
    </YStack>
  )

  if (step === 'allocate') {
    return (
      <YStack gap="$4">
        {mandatoryShortfall > 0 ? (
          <ErrorBanner>
            {`Tagihan dan batas aman minimum sudah melebihi pemasukanmu sebesar ${formatRupiah(mandatoryShortfall)}, sebelum menabung dan belanja.`}
          </ErrorBanner>
        ) : usedRecommendation ? (
          <Meta>
            {typedSavings > 0 && recommendation && recommendation.savings_commitment !== typedSavings
              ? `Saran tabungan ${formatRupiah(recommendation.savings_commitment)}; isianmu ${formatRupiah(typedSavings)} tetap dipakai.`
              : 'Saran sudah menyisihkan tagihan periode ini. Ubah angkanya kalau perlu.'}
          </Meta>
        ) : null}
        {expenseCategories.isError && !expenseCategories.data ? (
          <ErrorState what="kategori" onRetry={() => void expenseCategories.refetch()} />
        ) : null}
        {expenseCategories.data?.map((category) => (
          <YStack key={category.id} gap="$1">
            <FieldLabel htmlFor={`allocation-${category.id}`}>{category.name}</FieldLabel>
            <RupiahInput
              id={`allocation-${category.id}`}
              value={allocations[category.id] ?? 0}
              onChangeValue={(value) =>
                setAllocations((previous) => ({ ...previous, [category.id]: value }))
              }
            />
          </YStack>
        ))}
        {plan}
        <XStack gap="$2">
          <SecondaryButton flex={1} onPress={() => setStep('basics')}>
            <ButtonLabel color="$terjagaTua">Kembali</ButtonLabel>
          </SecondaryButton>
          <PrimaryButton flex={1} onPress={() => setStep('review')}>
            <ButtonLabel color="$putih">Lanjut</ButtonLabel>
          </PrimaryButton>
        </XStack>
      </YStack>
    )
  }

  return (
    <YStack gap="$4">
      {plan}
      {shortfall ? (
        <ErrorBanner>
          {`Rencana ini lebih besar ${formatRupiah(shortfall.shortfall)} dari pemasukanmu. Kurangi alokasinya, atau tetap aktifkan kalau memang disengaja.`}
        </ErrorBanner>
      ) : isConflict ? (
        <ErrorBanner>Sudah ada anggaran aktif di periode ini.</ErrorBanner>
      ) : createAndActivate.isError ? (
        <ErrorBanner>Anggaran belum aktif. Coba lagi.</ErrorBanner>
      ) : null}
      <YStack gap="$2">
        <PrimaryButton
          backgroundColor={shortfall ? '$peringatan' : '$terjaga'}
          disabled={createAndActivate.isPending}
          opacity={createAndActivate.isPending ? 0.5 : 1}
          onPress={() => handleSubmit(shortfall !== null)}
        >
          <ButtonLabel color="$putih">
            {createAndActivate.isPending
              ? 'Mengaktifkan...'
              : shortfall
                ? 'Tetap aktifkan'
                : 'Aktifkan anggaran'}
          </ButtonLabel>
        </PrimaryButton>
        <SecondaryButton disabled={createAndActivate.isPending} onPress={backToEdit}>
          <ButtonLabel color="$terjagaTua">Ubah alokasi</ButtonLabel>
        </SecondaryButton>
      </YStack>
    </YStack>
  )
}

function NewBudget() {
  const next = useNextBudget(useId())
  // A later answer renews bills and period, but never what the user typed.
  if (next.data) return <BudgetWizard next={next.data} />
  return next.isError ? (
    <ErrorState what="periode dan tagihanmu" onRetry={() => void next.refetch()} retrying={next.isFetching} />
  ) : (
    <SkeletonRows />
  )
}

export default function BudgetsScreen() {
  const router = useRouter()
  const { data: user } = useCurrentUser()
  const suggestions = useBudgetSuggestions()
  const suggestionCount = promotedSuggestionCount(suggestions.data?.length, user?.ai_consent)
  const activeBudget = useActiveBudget()
  const budget = activeBudget.data
  const safeToSpend = useSafeToSpend()
  const allCategories = useCategories()
  const categoriesById = useMemo(
    () => new Map((allCategories.data ?? []).map((category) => [category.id, category])),
    [allCategories.data],
  )

  const [creating, setCreating] = useState(false)

  const cashFlow = useCashFlowReport(budgetPeriodRange(budget, useToday()))
  const actualByCategory = useMemo(
    () => new Map((cashFlow.data?.budget_vs_actual ?? []).map((line) => [line.category_id, line.actual])),
    [cashFlow.data],
  )

  const risk = safeToSpend.data ? riskLevelMeta(safeToSpend.data.risk_level) : null

  return (
    <AppScreen gap="$6">
      <TabHeader title="Anggaran" />
      {budget ? (
        <>
          <YStack>
            <Meta marginBottom="$2">
              {budgetPeriodLabel(budget)}
            </Meta>
            <Row label="Pemasukan" amount={budget.expected_income} />
            <Row label="Mau ditabung" amount={budget.savings_commitment} />
            {safeToSpend.data && risk ? (
              <XStack
                justifyContent="space-between"
                gap="$3"
                paddingVertical={12}
                borderTopWidth={1}
                borderTopColor="$hairline"
              >
                <YStack flex={1}>
                  <Body>Rata-rata aman per hari</Body>
                  <Meta color={risk.color}>{risk.label}</Meta>
                </YStack>
                <Amount color={safeToSpend.data.daily < 0 ? '$peringatan' : '$tinta'}>
                  {formatRupiah(safeToSpend.data.daily)}
                </Amount>
              </XStack>
            ) : null}
          </YStack>

          {suggestionCount > 0 ? (
            <SecondaryButton
              backgroundColor="$leluasaMuda"
              onPress={() => router.push('/(app)/ai-review')}
            >
              <ButtonLabel color="$leluasaTeks">
                {`Tinjau ${suggestionCount} usulan anggaran`}
              </ButtonLabel>
            </SecondaryButton>
          ) : null}

          <YStack gap="$2">
            <SectionHeading>Alokasi kategori</SectionHeading>
            {cashFlow.data ? (
              <YStack>
                {budget.allocations.map((allocation) => (
                  <AllocationRow
                    key={allocation.category_id}
                    budgetId={budget.id}
                    categoryId={allocation.category_id}
                    name={categoriesById.get(allocation.category_id)?.name ?? 'Kategori'}
                    allocated={allocation.amount}
                    actual={actualByCategory.get(allocation.category_id) ?? 0}
                  />
                ))}
              </YStack>
            ) : cashFlow.isError ? (
              <ErrorState
                what="pemakaian anggaran"
                onRetry={() => void cashFlow.refetch()}
                retrying={cashFlow.isFetching}
              />
            ) : (
              <SkeletonRows />
            )}
          </YStack>
        </>
      ) : activeBudget.isError ? (
        <ErrorState
          what="anggaran"
          onRetry={() => void activeBudget.refetch()}
          retrying={activeBudget.isFetching}
        />
      ) : activeBudget.isLoading ? (
        <SkeletonRows />
      ) : creating ? (
        <NewBudget />
      ) : (
        <EmptyState
          title="Belum ada anggaran untuk periode ini"
          body="Bagi pemasukanmu ke tiap kategori, lalu lihat sisanya setiap kali kamu mencatat pengeluaran."
          action="Buat anggaran"
          onAction={() => setCreating(true)}
        />
      )}
    </AppScreen>
  )
}
