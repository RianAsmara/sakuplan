import { fireEvent, screen } from '@testing-library/react-native'
import OnboardingScreen from '../../app/(app)/onboarding'
import { api } from '../api/client'
import { answer, failure, renderScreen, settle, texts, valueOf } from '../testing/renderScreen'
import { clearDraft, loadDraft, saveDraft } from './savedDraft'
import { emptyDraft, problemOf, similarBill, toAnswers, toggleCost, togglePerson, COST_PRESETS, type Draft, type Known } from './draft'

const mockReplace = jest.fn()
const mockStore = new Map<string, string>()
jest.mock('expo-secure-store', () => ({
  getItemAsync: async (key: string) => mockStore.get(key) ?? null,
  setItemAsync: async (key: string, value: string) => void mockStore.set(key, value),
  deleteItemAsync: async (key: string) => void mockStore.delete(key),
}))
jest.mock('../api/client', () => ({ api: { get: jest.fn(), post: jest.fn() } }))
jest.mock('expo-router', () => ({
  useRouter: () => ({ replace: mockReplace }),
  Redirect: ({ href }: { href: string }) => {
    mockReplace(href)
    return null
  },
}))
jest.mock('react-native-safe-area-context', () => jest.requireActual('react-native-safe-area-context/jest/mock').default)
jest.mock('../time/today', () => {
  const today = new Date(2026, 11, 10, 9)
  return { useToday: () => today }
})

const user = { id: 'u', display_name: 'Rian', payday: 25, onboarding_status: 'pending' }
const part = {
  start: '2026-12-25',
  end: '2027-01-24',
  income: 8_000_000,
  carried_shortfall: 0,
  bills: 2_000_000,
  living: 2_400_000,
  reserve: 400_000,
  existing_goals: 0,
  dated: 0,
  savings: 0,
  unallocated: 3_200_000,
  shortfall: 0,
  bill_lines: [{ name: 'Sewa atau KPR', amount: 2_000_000, source: 'answer' }],
  living_lines: [{ name: 'Makan dan dapur', amount: 2_400_000, source: 'answer' }],
  costs: [],
}
const plan = {
  date: '2026-12-10',
  missing: [],
  first: null,
  full: part,
  most_savings: 3_200_000,
  most_reserve: 3_600_000,
  least_reserve: 0,
  extra_money: 0,
  one_month: 4_400_000,
  bills_on_payday: 0,
  instalments: 0,
  leftover: 0,
  warnings: [],
  saving_goal: { name: 'Dana darurat', target_amount: 4_400_000, source: 'estimate', per_cycle: 0 },
  replaces: [],
  preview_id: 'p1',
  needs_acknowledgement: false,
}

const goal = (id: string, name: string, monthly_commitment: number, target_date?: string) =>
  ({ id, name, monthly_commitment, target_date, target_amount: 6_000_000, status: 'active' }) as Known['goals'][number]

function serve(preview: object | Error = plan, me: object = user) {
  ;(api.get as jest.Mock).mockImplementation(answer({ '/v1/me': me, '/v1/accounts': { data: [] }, '/v1/bills': { data: [] }, '/v1/goals': { data: [] } }))
  ;(api.post as jest.Mock).mockImplementation(
    answer({ '/v1/onboarding/preview': preview, '/v1/onboarding/apply': { ...user, onboarding_status: 'completed' }, '/v1/onboarding/skip': { ...user, onboarding_status: 'skipped' } }),
  )
}
const press = async (text: string) => {
  await fireEvent.press(screen.getAllByText(text)[0])
  await settle()
}
const type = async (label: string, text: string) => fireEvent.changeText(screen.getByLabelText(label), text)
const posted = (url: string) => (api.post as jest.Mock).mock.calls.filter(([path]) => path === url).map(([, body]) => body)
const next = () => press('Lanjut')

beforeEach(() => {
  jest.clearAllMocks()
  mockStore.clear()
})

/** Answers all seven questions; leaves the screen on the plan. */
async function answerAll() {
  await press('Punya dana darurat')
  await next()
  await press('Makan dan dapur')
  await press('Sewa atau KPR')
  await next()
  await type('Tanggal gajian setiap bulan (1 sampai 31)', '25')
  await press('Kurang lebih tetap')
  await press('25 Des 2026')
  await next()
  await type('Pemasukan setiap bulan (Rp)', '8000000')
  await next()
  await press('Tambah tempat uangmu')
  await type('Saldo sekarang (Rp)', '1500000')
  await press('Ya')
  await next()
  const amounts = screen.getAllByLabelText('Jumlah setiap bulan (Rp)')
  await fireEvent.changeText(amounts[0], '2400000')
  await fireEvent.changeText(amounts[1], '2000000')
  await type('Tanggal jatuh tempo (1 sampai 31)', '5')
  await fireEvent.press(screen.getAllByText('Tidak').at(-1)!)
  await press('Belum')
  await next()
  await press('Lihat rencana')
}

it('turns seven answers into a plan and saves exactly the plan shown', async () => {
  serve()
  await renderScreen(<OnboardingScreen />)
  await answerAll()
  const answers = posted('/v1/onboarding/preview')[0]
  expect(answers).toMatchObject({
    payday: 25,
    next_income_on: '',
    income_received: false,
    income: 8_000_000,
    accounts: [{ name: 'Tunai', type: 'cash', balance: 1_500_000, spendable: true }],
    bills: [{ name: 'Sewa atau KPR', amount: 2_000_000, due_day: 5, first_due_date: '2027-01-05' }],
    bills_unsure: false,
    living: [{ name: 'Makan dan dapur', amount: 2_400_000 }],
    saving_goal: { name: 'Dana darurat', target_amount: null },
    savings: 0,
  })
  expect(answers.bills[0].account).toBe(answers.accounts[0].ref)
  expect(valueOf('Paling banyak bisa ditabung')).toBe('Rp3.200.000')
  expect(posted('/v1/onboarding/apply')).toHaveLength(0)

  await fireEvent.changeText(screen.getByLabelText('Ditabung untuk Dana darurat setiap gajian (Rp)'), '300000')
  await press('Hitung ulang')
  expect(posted('/v1/onboarding/preview').at(-1).savings).toBe(300_000)

  await press('Simpan dan pakai rencana ini')
  expect(posted('/v1/onboarding/apply')).toEqual([{ answers: { ...answers, savings: 300_000 }, preview_id: 'p1', acknowledge_shortfall: true, replace_budgets: true }])
  expect(mockReplace).toHaveBeenCalledWith('/(app)/(tabs)/home')
  expect(mockStore.size).toBe(0)
}, 30_000)

it('can be skipped', async () => {
  serve()
  await renderScreen(<OnboardingScreen />)
  await press('Lewati dulu')
  expect(posted('/v1/onboarding/skip')).toHaveLength(1)
  expect(mockReplace).toHaveBeenCalledWith('/(app)/(tabs)/home')
})

it('asks before leaving answers, and picks them up again', async () => {
  serve()
  const first = await renderScreen(<OnboardingScreen />)
  await press('Menabung untuk sesuatu')
  await type('Menabung untuk apa?', 'Kamera')
  await settle()
  await press('Lewati dulu')
  expect(posted('/v1/onboarding/skip')).toHaveLength(0)
  await press('Lanjutkan nanti')
  expect(posted('/v1/onboarding/skip')).toHaveLength(1)
  first.clear()
  await screen.unmount()

  await renderScreen(<OnboardingScreen />)
  expect(texts().join(' ')).toContain('Melanjutkan jawabanmu')
  expect(screen.getByLabelText('Menabung untuk apa?').props.value).toBe('Kamera')
  await press('Lewati dulu')
  await press('Hapus jawaban dan lewati')
  expect(posted('/v1/onboarding/skip')).toHaveLength(2)
  expect(mockStore.size).toBe(0)
}, 30_000)

it('keeps unfinished answers for their user, for a week, and asks again about the money the next day', async () => {
  const at = (day: number) => new Date(2026, 11, day, 9)
  const typed: Draft = { ...emptyDraft, received: 'yes', income: 5 }
  await saveDraft('u', typed, 3, at(1))
  expect(await loadDraft('u', at(1))).toMatchObject({ step: 3, draft: { received: 'yes', income: 5 } })
  expect((await loadDraft('u', at(2)))?.draft).toMatchObject({ received: undefined, income: 5 })
  expect(await loadDraft('u', at(8))).toBeNull()
  expect(mockStore.size).toBe(0)
  await saveDraft('u', typed, 3, at(1))
  expect(await loadDraft('someone else', at(1))).toBeNull()
  expect(mockStore.size).toBe(0)
  // A delete is never overtaken by a write that was still waiting.
  void saveDraft('u', typed, 1)
  void saveDraft('u', typed, 2)
  await clearDraft()
  expect(mockStore.size).toBe(0)
})

it('picks up a plan that was not complete', async () => {
  serve(plan, { ...user, payday: 28, onboarding_status: 'incomplete' })
  await renderScreen(<OnboardingScreen />)
  await next()
  await next()
  expect(screen.getByLabelText('Tanggal gajian setiap bulan (1 sampai 31)').props.value).toBe('28')
})

it('is over once it is completed', async () => {
  serve(plan, { ...user, onboarding_status: 'completed' })
  await renderScreen(<OnboardingScreen />)
  expect(mockReplace).toHaveBeenCalledWith('/(app)/(tabs)/home')
})

it('shows a shortfall as one, without an offer to save', async () => {
  const short = { ...part, reserve: 0, unallocated: 0, shortfall: 847_559 }
  serve({ ...plan, full: short, most_savings: 0, most_reserve: 0, warnings: ['SHORTFALL'], needs_acknowledgement: true, replaces: [{ id: 'b', start: '2026-12-01', end: '2026-12-31' }] })
  await renderScreen(<OnboardingScreen />)
  await answerAll()
  const shown = texts().join(' ')
  expect(valueOf('Kurang untuk kebutuhan')).toBe('Rp847.559')
  expect(shown).toContain('Kontak OJK di 157')
  expect(shown).toContain('Anggaranmu untuk 1 Des 2026 sampai 31 Des 2026 akan ditutup')
  expect(shown).not.toContain('Atur sendiri')
  expect(shown).not.toContain('Paling banyak bisa ditabung')
  await press('Saya paham, simpan')
  expect(posted('/v1/onboarding/apply')).toHaveLength(1)
}, 30_000)

it('never calls the rest available while something is open', async () => {
  serve({ ...plan, full: null, missing: ['living'], most_savings: 0, saving_goal: null })
  await renderScreen(<OnboardingScreen />)
  await answerAll()
  const shown = texts().join(' ')
  expect(shown).toContain('Belum diisi: belanja pokok.')
  expect(shown).not.toContain('Paling banyak')
  expect(shown).toContain('anggarannya belum dibuat')
  expect(shown).toContain('Simpan dulu, belum ada anggaran')
}, 30_000)

it('offers money left before payday, and sets it aside only when asked', async () => {
  const cost = { name: 'Sekolah', amount: 1_000_000, needed: 3_000_000, due: '2027-04-01', postponed: true }
  serve({
    ...plan,
    first: { ...part, start: '2026-12-10', end: '2026-12-24', unallocated: 500_000 },
    full: { ...part, costs: [cost] },
    leftover: 500_000,
    warnings: ['LARGE_COSTS_POSTPONED'],
  })
  await renderScreen(<OnboardingScreen />)
  await answerAll()
  expect(texts().join(' ')).toContain('Uang ini bisa disisihkan untuk Sekolah.')
  expect(posted('/v1/onboarding/preview')[0].use_leftover).toBe(false)
  await press('Sisihkan Rp500.000')
  expect(posted('/v1/onboarding/preview').at(-1).use_leftover).toBe(true)
  expect(texts()).toContain('Batal sisihkan')
}, 30_000)

it('shows a gap before payday as a note when income varies', async () => {
  serve({ ...plan, first: { ...part, start: '2026-12-10', end: '2026-12-24', unallocated: 0, shortfall: 300_000 }, warnings: ['FUTURE_INCOME_NOT_COUNTED'] })
  await renderScreen(<OnboardingScreen />)
  await answerAll()
  const shown = texts().join(' ')
  expect(shown).toContain('Uang di tanganmu kurang Rp300.000 sampai 24 Des 2026')
  expect(shown).not.toContain('Kekurangan ini ikut dihitung')
  expect(shown).toContain('Simpan dan pakai rencana ini')
}, 30_000)

it('asks to look again when a figure changed before saving', async () => {
  serve()
  await renderScreen(<OnboardingScreen />)
  await answerAll()
  ;(api.post as jest.Mock).mockImplementation(answer({ '/v1/onboarding/preview': plan, '/v1/onboarding/apply': failure(409) }))
  await press('Simpan dan pakai rencana ini')
  expect(texts().join(' ')).toContain('Ada angka yang baru berubah')
  expect(mockReplace).not.toHaveBeenCalled()
}, 30_000)

describe('the answers', () => {
  const known = (today: Date): Known => ({ today, accounts: [{ id: 'a', name: 'Tunai' }], goals: [goal('m', 'Motor', 100_000)] })
  const bill = { id: 'b', name: 'Listrik', amount: 300_000, due_day: 5, category_id: COST_PRESETS[3].categoryId, active: true } as Parameters<typeof similarBill>[1][number]
  const base: Draft = { ...emptyDraft, paydayText: '25', varies: 'no', income: 5_000_000 }

  it('asks whether the money of a payday within a week is in already', () => {
    const dec24 = known(new Date(2026, 11, 24, 9))
    expect(problemOf(2, base, dec24)).toContain('sudah masuk atau belum')
    expect(problemOf(2, { ...base, received: 'yes' }, dec24)).toBeNull()
    expect(toAnswers({ ...base, received: 'yes' }, dec24).income_received).toBe(true)
    expect(problemOf(2, { ...base, received: 'no' }, dec24)).toContain('kapan uang berikutnya')
    // Far from the payday an earlier answer counts for nothing.
    expect(toAnswers({ ...base, received: 'yes' }, known(new Date(2026, 11, 10))).income_received).toBe(false)
  })

  it.each([
    ['28/12/2026', '2026-12-28'],
    ['01/01/2027', '2027-01-01'],
    ['02/01/2027', undefined], // eight days late
    ['24/12/2026', undefined], // yesterday
    ['18/01/2027', '2027-01-18'], // a week before the next payday
    ['17/01/2027', undefined],
  ])('money coming on %s, seen on the payday', (incomeOnText, sent) => {
    const draft: Draft = { ...base, received: 'no', incomeOn: 'other', incomeOnText }
    const payday = known(new Date(2026, 11, 25, 9))
    expect(problemOf(2, draft, payday) === null).toBe(sent !== undefined)
    if (sent) expect(toAnswers(draft, payday).next_income_on).toBe(sent)
  })

  it('leaves blank costs open instead of counting them as zero', () => {
    let draft = base
    for (const name of ['Makan dan dapur', 'Sewa atau KPR']) draft = toggleCost(draft, COST_PRESETS.find((preset) => preset.name === name)!)
    const now = known(new Date(2026, 11, 10))
    expect(problemOf(5, draft, now)).toBeNull()
    expect(toAnswers(draft, now)).toMatchObject({ living: null, bills: [], bills_unsure: true })
    expect(toAnswers(base, now)).toMatchObject({ living: null, bills_unsure: false })
  })

  it('refuses names that are taken and rows that are half filled in', () => {
    const now = known(new Date(2026, 11, 10))
    expect(problemOf(0, { ...base, purpose: 'saving', goalName: ' motor ', goalTarget: 1 }, now)).toContain('sudah punya target')
    expect(problemOf(4, { ...base, accounts: [{ id: 'x', name: 'tunai', type: 'cash', balance: 1, spendable: 'yes', zeroConfirmed: false }] }, now)).toContain('dua akun')
    expect(problemOf(4, { ...base, accounts: [{ id: 'x', name: 'BCA', type: 'bank', balance: 0, spendable: 'yes', zeroConfirmed: false }] }, now)).toContain('memang Rp0')
    expect(problemOf(6, { ...base, large: [{ id: 'l', name: 'Mudik', amount: 0, dateText: '01/03/2027' }] }, now)).toContain('Lengkapi')
  })

  it('continues goals from a plan that was not complete instead of adding them again', () => {
    const now: Known = {
      ...known(new Date(2026, 11, 10)),
      goals: [goal('d', 'Dana darurat', 0, '2027-12-31T00:00:00Z'), goal('s', 'Sekolah', 0, '2027-07-01T00:00:00Z'), goal('k', 'Kamera', 0), goal('m', 'Motor', 100_000)],
    }
    const emergency: Draft = { ...base, purpose: 'emergency', savings: 200_000, largeGoalIds: ['d', 's'] }
    expect(problemOf(0, emergency, now)).toBeNull()
    expect(problemOf(6, emergency, now)).toBeNull()
    expect(toAnswers(emergency, now)).toMatchObject({
      saving_goal: { goal_id: 'd' },
      savings: 200_000,
      large_costs: [{ goal_id: 's', date: '2027-07-01' }], // never the goal that is saved for already
    })
    const saving: Draft = { ...base, purpose: 'saving' }
    expect(problemOf(0, saving, now)).toContain('Pilih target')
    expect(problemOf(0, { ...saving, goalId: 'k' }, now)).toBeNull()
    expect(toAnswers({ ...saving, goalId: 'k', savings: 1 }, now)).toMatchObject({ saving_goal: { goal_id: 'k' }, savings: 1, large_costs: [] })
    expect(problemOf(0, { ...saving, goalId: 'new', goalName: 'motor', goalTarget: 1 }, now)).toContain('sudah punya target')
  })

  it('recognises a cost that is a bill already', () => {
    const cost = { id: 'c', name: 'Listrik dan air', categoryId: bill.category_id, amount: 250_000, fixed: true, due: { dayText: '5' } }
    expect(similarBill(cost, [bill])).toBe(bill)
    expect(similarBill({ ...cost, due: { dayText: '6' } }, [bill])).toBeUndefined()
    expect(similarBill({ ...cost, fixed: false, amount: 300_000 }, [bill])).toBe(bill)
    expect(similarBill({ ...cost, categoryId: 'other', name: ' listrik ' }, [bill])).toBe(bill)
    expect(similarBill({ ...cost, categoryId: 'other' }, [bill])).toBeUndefined()
    expect(similarBill(cost, [{ ...bill, active: false }])).toBeUndefined()
  })

  it('drops the costs of someone who is no longer paid for, but not what was typed', () => {
    let draft = togglePerson(base, 'children')
    for (const name of ['SPP', 'Les']) draft = toggleCost(draft, COST_PRESETS.find((preset) => preset.name === name)!)
    draft.costs[0].amount = 500_000
    expect(togglePerson(draft, 'children').costs.map((cost) => cost.name)).toEqual(['SPP'])
  })
})
