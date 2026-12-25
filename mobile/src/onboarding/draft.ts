import type { components } from '../api/client'
import { firstDueDateOf, type DueAnswers } from '../bills/firstDueDate'
import { daysBetween, fromDateOnly, toDateOnly } from '../format/date'
import { parseDateInput } from '../format/dateInput'
import { nextPayday } from '../profile/nextPayday'

type Goal = components['schemas']['Goal']
type Bill = components['schemas']['Bill']
export type Answers = components['schemas']['OnboardingAnswers']
type AccountType = components['schemas']['AccountType']

export type Purpose = 'payday' | 'emergency' | 'saving' | 'debt'
export type Person = 'partner' | 'children' | 'parents' | 'others'

export interface AccountRow {
  id: string
  name: string
  type: AccountType
  balance: number
  /** For daily spending. Asked, because it decides what counts as money to spend. */
  spendable?: 'yes' | 'no'
  zeroConfirmed: boolean
}

export interface CostRow {
  id: string
  name: string
  categoryId?: string
  amount: number
  /** Paid on a fixed day of the month: a bill. Otherwise a living cost per month. */
  fixed: boolean
  due: DueAnswers
  accountId?: string
}

export interface LargeRow {
  id: string
  name: string
  amount: number
  dateText: string
}

/** Everything typed so far. Until the plan is saved it is only on this phone, see savedDraft. */
export interface Draft {
  purpose?: Purpose
  /** Continue this goal, which asks for nothing yet, or 'new'. */
  goalId?: string
  goalName: string
  goalTarget: number
  goalDateText: string
  people: Person[]
  paydayText: string
  noPayday: boolean
  varies?: 'yes' | 'no'
  /** The money of `nearPayday` is in already. */
  received?: 'yes' | 'no'
  incomeOn?: 'payday' | 'other'
  incomeOnText: string
  income: number
  incomeUnsure: boolean
  accounts: AccountRow[]
  costs: CostRow[]
  large: LargeRow[]
  /** Goals from before, with a date, to set money aside for. */
  largeGoalIds: string[]
  savings: number
  reserve: number | null
  /** Set money left before the payday aside for large costs that are not covered. */
  useLeftover: boolean
}

export const emptyDraft: Draft = {
  goalName: '',
  goalTarget: 0,
  goalDateText: '',
  people: [],
  paydayText: '',
  noPayday: false,
  incomeOnText: '',
  income: 0,
  incomeUnsure: false,
  accounts: [],
  costs: [],
  large: [],
  largeGoalIds: [],
  savings: 0,
  reserve: null,
  useLeftover: false,
}

const category = (last: string) => `00000000-0000-4000-8000-000000000${last}`
export const INSTALMENT_CATEGORY = category('110')

interface Preset {
  name: string
  categoryId: string
  fixed: boolean
  /** Shown only when this person is paid for. */
  person?: Person
}

/** Costs to tick off. They only decide which rows the user fills in; no amount is suggested. */
export const COST_PRESETS: Preset[] = [
  { name: 'Makan dan dapur', categoryId: category('101'), fixed: false },
  { name: 'Transportasi', categoryId: category('102'), fixed: false },
  { name: 'Pulsa dan internet', categoryId: category('103'), fixed: false },
  { name: 'Listrik dan air', categoryId: category('103'), fixed: true },
  { name: 'Sewa atau KPR', categoryId: category('104'), fixed: true },
  { name: 'Cicilan', categoryId: INSTALMENT_CATEGORY, fixed: true },
  { name: 'Obat dan kesehatan', categoryId: category('105'), fixed: false },
  { name: 'Popok dan susu', categoryId: category('108'), fixed: false, person: 'children' },
  { name: 'Pengasuh', categoryId: category('108'), fixed: true, person: 'children' },
  { name: 'SPP', categoryId: category('106'), fixed: true, person: 'children' },
  { name: 'Uang saku anak', categoryId: category('108'), fixed: false, person: 'children' },
  { name: 'Les', categoryId: category('106'), fixed: true, person: 'children' },
  { name: 'Kiriman orang tua', categoryId: category('109'), fixed: true, person: 'parents' },
  { name: 'Bantuan keluarga', categoryId: category('109'), fixed: false, person: 'others' },
]

let lastId = 0
/** An id within the draft, also unique in one that is picked up later. The API wants one for a new account. */
export const newId = () => `baru-${Date.now().toString(36)}-${++lastId}`

export function toggleCost(draft: Draft, preset: Preset): Draft {
  const has = draft.costs.some((cost) => cost.name === preset.name)
  return {
    ...draft,
    costs: has
      ? draft.costs.filter((cost) => cost.name !== preset.name)
      : [...draft.costs, { id: newId(), name: preset.name, categoryId: preset.categoryId, fixed: preset.fixed, amount: 0, due: { dayText: '' } }],
  }
}

/** Without someone, the costs that belong to them go too, unless an amount was typed. */
export function togglePerson(draft: Draft, person: Person): Draft {
  if (!draft.people.includes(person)) return { ...draft, people: [...draft.people, person] }
  const theirs = new Set(COST_PRESETS.filter((preset) => preset.person === person).map((preset) => preset.name))
  return {
    ...draft,
    people: draft.people.filter((other) => other !== person),
    costs: draft.costs.filter((cost) => cost.amount > 0 || !theirs.has(cost.name)),
  }
}

export interface Known {
  today: Date
  accounts: { id: string; name: string }[]
  goals: Goal[]
}

/** Goals that ask for nothing yet, such as those of a plan that was not complete. */
export const openGoals = (known: Known) => known.goals.filter((goal) => goal.status === 'active' && goal.monthly_commitment === 0)

/** The goal from before that the plan saves for, if any. */
export function continuedGoal(draft: Draft, known: Known): Goal | undefined {
  if (draft.purpose === 'emergency') return openGoals(known).find((goal) => same(goal.name, goalNameOf(draft)))
  return draft.purpose === 'saving' ? openGoals(known).find((goal) => goal.id === draft.goalId) : undefined
}

/** Goals from before that can be treated as a large cost: they have a date to come. */
export const openCosts = (draft: Draft, known: Known) =>
  openGoals(known).filter((goal) => goal.target_date && goal.target_date.slice(0, 10) >= toDateOnly(known.today) && goal.id !== continuedGoal(draft, known)?.id)

/** A bill from before that a cost may repeat. Counted twice, it would be reserved twice. */
export function similarBill(cost: CostRow, bills: Bill[]): Bill | undefined {
  if (cost.amount === 0) return undefined
  return bills.find(
    (bill) =>
      bill.active &&
      (same(bill.name, cost.name) ||
        (bill.category_id === cost.categoryId && (bill.amount === cost.amount || (cost.fixed && String(bill.due_day) === cost.due.dayText)))),
  )
}

/** 1, the calendar month, when the user has no payday. */
export const paydayOf = (draft: Draft) => (draft.noPayday ? 1 : Number(draft.paydayText))

export function isPayday(payday: number, today: Date): boolean {
  const yesterday = new Date(today.getFullYear(), today.getMonth(), today.getDate() - 1, 12)
  return toDateOnly(nextPayday(payday, yesterday)) === toDateOnly(today)
}

/** A payday today or within a week, whose money may have come early. */
export function nearPayday(payday: number, today: Date): Date | null {
  if (isPayday(payday, today)) return today
  const next = nextPayday(payday, today)
  return daysBetween(today, next) <= 7 ? next : null
}

/** Accounts a bill can be paid from: the user's own and the new ones. */
export const payers = (draft: Draft, known: Known) => [
  ...known.accounts,
  ...draft.accounts.map((account) => ({ id: account.id, name: account.name.trim() || 'Akun baru' })),
]

function payerOf(cost: CostRow, draft: Draft, known: Known): string | undefined {
  const options = payers(draft, known)
  return options.length === 1 ? options[0].id : options.find((option) => option.id === cost.accountId)?.id
}

const same = (a: string, b: string) => a.trim().toLowerCase() === b.trim().toLowerCase()
const repeated = (names: string[]) => names.find((name, index) => names.some((other, i) => i < index && same(name, other)))

export const STEP_COUNT = 7

/** What is wrong with the answer to a question, or null. Unanswered is fine wherever the plan can say so. */
export function problemOf(step: number, draft: Draft, known: Known): string | null {
  const today = toDateOnly(known.today)
  if (step === 0) {
    if (draft.purpose !== 'saving' && draft.purpose !== 'emergency') return null
    if (continuedGoal(draft, known)) return null
    const name = goalNameOf(draft)
    if (draft.purpose === 'saving' && openGoals(known).length > 0 && !draft.goalId) return 'Pilih target yang sudah ada, atau target baru.'
    if (!name) return 'Beri nama tabunganmu, misalnya "Motor".'
    if (known.goals.some((other) => same(other.name, name)))
      return draft.purpose === 'emergency'
        ? 'Target Dana darurat sudah tercatat dan ikut dihitung. Pilih tujuan lain.'
        : `Kamu sudah punya target bernama ${name}. Pakai nama lain.`
    if (draft.purpose === 'saving' && draft.goalTarget === 0) return 'Isi jumlah yang ingin dikumpulkan.'
    const date = parseDateInput(draft.goalDateText)
    if (draft.goalDateText !== '' && (!date || date <= today)) return 'Isi tanggal setelah hari ini, misalnya 31/12/2027.'
  }
  if (step === 2) {
    const payday = paydayOf(draft)
    if (!(payday >= 1 && payday <= 31)) return 'Isi tanggal 1 sampai 31, atau pilih "Tidak ada tanggal tetap".'
    if (!draft.varies) return 'Pilih pemasukanmu tetap atau tidak tetap.'
    const near = nearPayday(payday, known.today)
    if (near && !draft.received) return 'Pilih uangnya sudah masuk atau belum.'
    if (!near || draft.received === 'no') {
      if (!draft.incomeOn) return 'Pilih kapan uang berikutnya masuk.'
      if (draft.incomeOn === 'other' && !incomeDate(draft, known.today))
        return 'Isi tanggal mulai hari ini, paling jauh 7 hari sebelum atau sesudah tanggal gajianmu.'
    }
  }
  if (step === 3 && draft.income === 0 && !draft.incomeUnsure) return 'Isi jumlahnya, atau pilih "Belum yakin".'
  if (step === 4) {
    if (known.accounts.length + draft.accounts.length === 0) return 'Tambahkan minimal satu tempat uangmu.'
    if (draft.accounts.some((account) => account.name.trim() === '')) return 'Beri nama setiap akun.'
    const twice = repeated([...known.accounts.map((account) => account.name), ...draft.accounts.map((account) => account.name)])
    if (twice) return `Ada dua akun bernama ${twice.trim()}. Bedakan namanya.`
    for (const account of draft.accounts) {
      if (!account.spendable) return `Pilih apakah ${account.name.trim()} dipakai untuk belanja sehari-hari.`
      if (account.balance === 0 && !account.zeroConfirmed) return `Isi saldo ${account.name.trim()}, atau pastikan saldonya memang Rp0.`
    }
  }
  if (step === 5) {
    for (const cost of draft.costs) {
      if (cost.name.trim() === '') return 'Beri nama setiap biaya, atau hapus barisnya.'
      if (!cost.categoryId) return `Pilih kategori ${cost.name.trim()}.`
      if (!cost.fixed || cost.amount === 0) continue
      if (!firstDueDateOf(cost.due, known.today)) return `Lengkapi jatuh tempo ${cost.name.trim()}.`
      if (!payerOf(cost, draft, known)) return `Pilih akun untuk membayar ${cost.name.trim()}.`
    }
  }
  if (step === 6) {
    for (const cost of draft.large) {
      const date = parseDateInput(cost.dateText)
      if (cost.name.trim() === '' || cost.amount === 0 || !date || date < today)
        return 'Lengkapi nama, jumlah, dan tanggal setiap biaya, atau hapus barisnya.'
    }
    const twice = repeated([...known.goals.map((goal) => goal.name), continuedGoal(draft, known) ? '' : goalNameOf(draft), ...draft.large.map((cost) => cost.name)].filter(Boolean))
    if (twice) return `Nama ${twice.trim()} sudah dipakai. Pakai nama lain.`
  }
  return null
}

export function goalNameOf(draft: Draft): string {
  if (draft.purpose === 'emergency') return 'Dana darurat'
  return draft.purpose === 'saving' ? draft.goalName.trim() : ''
}

/** The day the money comes when it is not the payday, or null when that day is not possible. */
function incomeDate(draft: Draft, today: Date): string | null {
  const date = parseDateInput(draft.incomeOnText)
  if (!date || date < toDateOnly(today)) return null
  const next = nextPayday(paydayOf(draft), today)
  const lastMonth = new Date(next.getFullYear(), next.getMonth() - 1, 1)
  const last = nextPayday(paydayOf(draft), new Date(lastMonth.getTime() - 1))
  return [last, next].some((payday) => Math.abs(daysBetween(payday, fromDateOnly(date))) <= 7) ? date : null
}

/** Names of the costs without an amount: "belum yakin". */
export const unsureCosts = (draft: Draft) => draft.costs.filter((cost) => cost.amount === 0).map((cost) => cost.name.trim())

/** The request for the API. Call it only when no question has a problem. */
export function toAnswers(draft: Draft, known: Known): Answers {
  const payday = paydayOf(draft)
  const received = nearPayday(payday, known.today) !== null && draft.received === 'yes'
  const living = draft.costs.filter((cost) => !cost.fixed)
  const bills = draft.costs.filter((cost) => cost.fixed)
  const goal = goalNameOf(draft)
  const continued = continuedGoal(draft, known)
  return {
    payday,
    next_income_on: !received && draft.incomeOn === 'other' ? (incomeDate(draft, known.today) ?? '') : '',
    income_received: received,
    income_varies: draft.varies === 'yes',
    income: draft.incomeUnsure ? null : draft.income,
    accounts: draft.accounts.map(({ id, name, type, balance, spendable }) => ({
      ref: id,
      name: name.trim(),
      type,
      balance,
      spendable: spendable === 'yes',
    })),
    bills: bills
      .filter((cost) => cost.amount > 0)
      .map((cost) => ({
        name: cost.name.trim(),
        amount: cost.amount,
        due_day: Number(cost.due.dayText),
        category_id: cost.categoryId ?? '',
        account: payerOf(cost, draft, known) ?? '',
        first_due_date: firstDueDateOf(cost.due, known.today) ?? '',
      })),
    bills_unsure: bills.some((cost) => cost.amount === 0),
    // Nobody lives on nothing: no row at all is a question left open, not zero.
    living:
      living.length === 0 || living.some((cost) => cost.amount === 0)
        ? null
        : living.map((cost) => ({ name: cost.name.trim(), category_id: cost.categoryId ?? '', amount: cost.amount })),
    saving_goal: continued
      ? { goal_id: continued.id, name: continued.name }
      : goal
      ? {
          name: goal,
          target_amount: draft.goalTarget > 0 ? draft.goalTarget : null,
          target_date: parseDateInput(draft.goalDateText) ?? '',
        }
      : null,
    large_costs: [
      ...openCosts(draft, known)
        .filter((cost) => draft.largeGoalIds.includes(cost.id))
        .map((cost) => ({ goal_id: cost.id, name: cost.name, amount: cost.target_amount, date: cost.target_date!.slice(0, 10) })),
      ...draft.large.map((cost) => ({
        name: cost.name.trim(),
        amount: cost.amount,
        date: parseDateInput(cost.dateText) ?? '',
      })),
    ],
    savings: continued || goal ? draft.savings : 0,
    reserve: draft.reserve,
    use_leftover: draft.useLeftover,
  }
}
