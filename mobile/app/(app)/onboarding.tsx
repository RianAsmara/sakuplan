import { useEffect, useState } from 'react'
import { BackHandler } from 'react-native'
import { Redirect, useRouter } from 'expo-router'
import { XStack, YStack } from 'tamagui'
import { useAccounts } from '../../src/accounts/useAccounts'
import { useCurrentUser } from '../../src/auth/useCurrentUser'
import { useBills } from '../../src/bills/useBills'
import { AppScreen } from '../../src/components/AppScreen'
import { ErrorBanner } from '../../src/components/ErrorBanner'
import { ProgressBar } from '../../src/components/ProgressBar'
import { Body, ButtonLabel, InlineAction, Meta, PrimaryButton, SecondaryButton, TabTitle } from '../../src/components/primitives'
import { ErrorState, SkeletonRows } from '../../src/components/states'
import { useGoals } from '../../src/goals/useGoals'
import { emptyDraft, problemOf, STEP_COUNT, toAnswers, type Draft, type Known } from '../../src/onboarding/draft'
import { PlanResult } from '../../src/onboarding/PlanResult'
import { CostsStep, IncomeStep, LargeCostsStep, MoneyStep, PaydayStep, PeopleStep, PurposeStep } from '../../src/onboarding/steps'
import { useSkipOnboarding } from '../../src/onboarding/useOnboarding'
import { useToday } from '../../src/time/today'

const HOME = '/(app)/(tabs)/home'

/** Each question says why it is asked. */
const QUESTIONS = [
  { title: 'Apa yang paling ingin kamu capai?', why: 'Supaya rencananya mendahulukan hal itu.' },
  { title: 'Siapa yang ikut kamu biayai?', why: 'Hanya untuk memilih biaya yang ditanya nanti. Jawaban ini tidak disimpan.' },
  { title: 'Kapan uangmu masuk?', why: 'Rencana dihitung dari gajian ke gajian, bukan per tanggal 1.' },
  { title: 'Berapa yang kamu terima?', why: 'Dari sini tagihan dan belanja pokok dibayar.' },
  { title: 'Berapa uangmu sekarang?', why: 'Uang ini yang dipakai sampai pemasukan berikutnya.' },
  { title: 'Berapa biaya rutinmu?', why: 'Tagihan disisihkan lebih dulu, lalu belanja pokok.' },
  { title: 'Ada biaya besar sebentar lagi?', why: 'Supaya bisa dicicil dari sekarang, termasuk hal yang berbeda bulan ini.' },
]

export default function OnboardingScreen() {
  const router = useRouter()
  const today = useToday()
  const user = useCurrentUser()
  const accounts = useAccounts()
  const bills = useBills()
  const goals = useGoals()
  const skip = useSkipOnboarding()
  const [draft, setDraft] = useState<Draft>(emptyDraft)
  const [step, setStep] = useState(0)
  const [problem, setProblem] = useState<string | null>(null)
  // The payday of a plan that was not complete is known already.
  const [prefilled, setPrefilled] = useState(false)
  if (!prefilled && user.data) {
    setPrefilled(true)
    if (user.data.onboarding_status === 'incomplete') setDraft((previous) => ({ ...previous, paydayText: String(user.data.payday) }))
  }
  const change = (patch: Partial<Draft>) => {
    setProblem(null)
    setDraft((previous) => ({ ...previous, ...patch }))
  }
  const goTo = (next: number, message: string | null = null) => {
    setProblem(message)
    setStep(next)
  }

  // The answers are only here, so the back button must not throw them away.
  useEffect(() => {
    const subscription = BackHandler.addEventListener('hardwareBackPress', () => {
      if (step === 0) return false
      setProblem(null)
      setStep(step - 1)
      return true
    })
    return () => subscription.remove()
  }, [step])

  if (user.data?.onboarding_status === 'completed') return <Redirect href={HOME} />

  const queries = [user, accounts, bills, goals]
  if (!user.data || !accounts.data || !bills.data || !goals.data) {
    const failed = queries.filter((query) => query.isError && !query.data)
    return (
      <AppScreen>
        {failed.length > 0 ? (
          <ErrorState what="datamu" onRetry={() => failed.forEach((query) => void query.refetch())} retrying={failed.some((query) => query.isFetching)} />
        ) : (
          <SkeletonRows />
        )}
      </AppScreen>
    )
  }

  const known: Known = { today, accounts: accounts.data, goals: goals.data }
  const props = { draft, change, known }
  const done = () => router.replace(HOME)

  function next() {
    const found = problemOf(step, draft, known)
    if (found) return setProblem(found)
    if (step < STEP_COUNT - 1) return goTo(step + 1)
    // An earlier answer can have become impossible, such as the account of a bill.
    for (let earlier = 0; earlier < STEP_COUNT; earlier++) {
      const message = problemOf(earlier, draft, known)
      if (message) return goTo(earlier, message)
    }
    goTo(STEP_COUNT)
  }

  const question = QUESTIONS[step]
  return (
    <AppScreen key={step} gap="$6">
      <YStack gap="$3">
        <XStack justifyContent="space-between" alignItems="center" minHeight={48} gap="$3">
          <Meta>{question ? `Pertanyaan ${step + 1} dari ${STEP_COUNT}` : 'Rencana pertamamu'}</Meta>
          <InlineAction hitSlop={14} accessibilityRole="button" disabled={skip.isPending} onPress={() => skip.mutate(undefined, { onSuccess: done })}>
            {skip.isPending ? 'Sebentar...' : 'Lewati dulu'}
          </InlineAction>
        </XStack>
        <ProgressBar pct={(Math.min(step + 1, STEP_COUNT) / STEP_COUNT) * 100} fill="$terjaga" />
        {skip.isError ? <ErrorBanner>Belum bisa dilewati. Periksa koneksimu, lalu coba lagi.</ErrorBanner> : null}
        <TabTitle accessibilityRole="header">{question ? question.title : 'Rencana satu gajian'}</TabTitle>
        <Body color="$kulit">{question ? question.why : 'Belum ada yang disimpan. Periksa angkanya dulu.'}</Body>
      </YStack>

      {step === 0 ? <PurposeStep {...props} /> : null}
      {step === 1 ? <PeopleStep {...props} /> : null}
      {step === 2 ? <PaydayStep {...props} /> : null}
      {step === 3 ? <IncomeStep {...props} /> : null}
      {step === 4 ? <MoneyStep {...props} /> : null}
      {step === 5 ? <CostsStep {...props} bills={bills.data.filter((bill) => bill.active)} /> : null}
      {step === 6 ? <LargeCostsStep {...props} /> : null}
      {step === STEP_COUNT ? <PlanResult draft={draft} answers={toAnswers(draft, known)} change={change} onEdit={goTo} onDone={done} /> : null}

      {problem ? <ErrorBanner>{problem}</ErrorBanner> : null}
      <XStack gap="$2">
        {step > 0 ? (
          <SecondaryButton flex={1} onPress={() => goTo(step - 1)}>
            <ButtonLabel color="$terjagaTua">Kembali</ButtonLabel>
          </SecondaryButton>
        ) : null}
        {question ? (
          <PrimaryButton flex={1} onPress={next}>
            <ButtonLabel color="$putih">{step === STEP_COUNT - 1 ? 'Lihat rencana' : 'Lanjut'}</ButtonLabel>
          </PrimaryButton>
        ) : null}
      </XStack>
    </AppScreen>
  )
}
