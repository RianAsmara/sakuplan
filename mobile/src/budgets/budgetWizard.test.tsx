import { fireEvent, screen } from '@testing-library/react-native'
import BudgetsScreen from '../../app/(app)/(tabs)/budgets'
import { api } from '../api/client'
import { NextBudgetNote } from './NextBudgetNote'
import { answer, failure, renderScreen, settle, texts, valueOf } from '../testing/renderScreen'

jest.mock('../api/client', () => ({ api: { get: jest.fn(), post: jest.fn(), put: jest.fn() } }))
jest.mock('expo-router', () => ({ useRouter: () => ({ push: jest.fn() }), router: {} }))
jest.mock('react-native-safe-area-context', () =>
  jest.requireActual('react-native-safe-area-context/jest/mock').default,
)

const post = api.post as jest.Mock
const recommendation = {
  mode: 'balanced',
  fixed_bills: 1_000_000,
  savings_commitment: 800_000,
  minimum_buffer: 0,
  allocations: { food: 3_200_000 },
  unallocated: 0,
  warnings: [] as string[],
  reason_codes: [],
}

const next = {
  start_date: '2026-12-25',
  end_date: '2027-01-24',
  previous_end: '',
  expected_income: 0,
  fixed_bills: 1_000_000,
  savings_commitment: 0,
  minimum_buffer: 0,
  allocations: {},
  goals: [],
}

function serve(proposal: object | Error) {
  ;(api.get as jest.Mock).mockReset().mockImplementation(
    answer({
      '/v1/budgets/active': failure(404),
      '/v1/budgets/next': proposal,
      '/v1/me': { minimum_buffer: 0, payday: 25, ai_consent: false },
      '/v1/categories': { data: [{ id: 'food', name: 'Makanan', kind: 'expense' }] },
      '/v1/planning/suggestions': { data: [] },
    }),
  )
}

async function open() {
  await renderScreen(<BudgetsScreen />)
  await fireEvent.press(screen.getByText('Buat anggaran'))
  await settle()
}

async function fill(income: string, savings: string, button: string) {
  await open()
  const fields = screen.getAllByPlaceholderText('0')
  await fireEvent.changeText(fields[0], income)
  await fireEvent.changeText(fields[1], savings)
  await fireEvent.press(screen.getByText(button))
  await settle()
}

beforeEach(() => {
  post.mockReset()
  serve(next)
})

describe('budget wizard', () => {
  it('gives bills their own row, so nothing is left unallocated', async () => {
    // 5.000.000 - 1.000.000 bills - 800.000 savings - 3.200.000 food = 0
    post.mockResolvedValue({ data: recommendation })
    await fill('5000000', '', 'Hitung saran alokasi')
    expect(valueOf('Belum dialokasikan')).toBe('Rp0')
    expect(texts()).toContain('-Rp1.000.000')

    await fireEvent.press(screen.getByText('Lanjut'))
    expect(texts()).toEqual(
      expect.arrayContaining(['Tagihan periode ini', '-Rp1.000.000', '-Rp800.000', '-Rp3.200.000']),
    )
    expect(valueOf('Belum dialokasikan')).toBe('Rp0')
  })

  it('sets the bills aside when the user fills it in', async () => {
    // 5.000.000 - 1.000.000 bills - 500.000 savings = 3.500.000; no allocation is filled in.
    post.mockResolvedValue({ data: recommendation })
    await fill('5000000', '500000', 'Isi sendiri')
    expect(texts()).toContain('-Rp1.000.000')
    expect(valueOf('Belum dialokasikan')).toBe('Rp3.500.000')
  })

  it('shows the shortfall and keeps the savings typed when bills exceed the income', async () => {
    serve({ ...next, fixed_bills: 3_500_000 })
    // 3.000.000 - 3.500.000 bills = -500.000, and -1.000.000 with the 500.000 savings.
    post.mockResolvedValue({
      data: {
        ...recommendation,
        fixed_bills: 3_500_000,
        savings_commitment: 0,
        allocations: {},
        unallocated: -500_000,
        warnings: ['MANDATORY_OBLIGATIONS_EXCEED_INCOME'],
      },
    })
    await fill('3000000', '500000', 'Hitung saran alokasi')
    expect(texts()).toContain('-Rp500.000')
    expect(texts().join(' ')).toContain('melebihi pemasukanmu sebesar Rp500.000')
    expect(valueOf('Kurang')).toBe('-Rp1.000.000')
    expect(texts()).not.toContain('Belum dialokasikan')
  })

  it('keeps the savings typed when the suggestion is higher', async () => {
    // 5.000.000 - 1.000.000 - 500.000 - 3.200.000 = 300.000
    post.mockResolvedValue({ data: recommendation })
    await fill('5000000', '500000', 'Hitung saran alokasi')
    expect(valueOf('Belum dialokasikan')).toBe('Rp300.000')
    expect(texts().join(' ')).toContain('Saran tabungan Rp800.000')
  })

  it('shows no form without the period and the bills', async () => {
    serve(failure())
    await open()
    expect(screen.queryByPlaceholderText('0')).toBeNull()
    expect(texts().join(' ')).toContain('periode dan tagihanmu')
  })

  it('saves the last figures for the payday cycle that the API gives', async () => {
    // 8.000.000 - 150.000 - 800.000 - 400.000 - 2.400.000 = 4.250.000
    serve({
      ...next,
      start_date: '2027-01-25',
      end_date: '2027-02-24',
      previous_end: '2027-01-24',
      expected_income: 8_000_000,
      fixed_bills: 150_000,
      savings_commitment: 800_000,
      minimum_buffer: 400_000,
      allocations: { food: 2_400_000 },
      goals: [{ name: 'Sekolah', amount: 500_000, target_date: '2027-07-01' }],
    })
    await open()
    const shown = texts().join(' ')
    expect(shown).toContain('Untuk 25 Jan 2027 sampai 24 Feb 2027.')
    expect(shown).toContain('Sekolah perlu Rp500.000, targetnya 1 Jul 2027.')
    await fireEvent.press(screen.getByText('Pakai alokasi periode lalu'))
    expect(post).not.toHaveBeenCalled()
    expect(valueOf('Belum dialokasikan')).toBe('Rp4.250.000')
    await fireEvent.press(screen.getByText('Lanjut'))
    post.mockResolvedValue({ data: { id: 'b1' } })
    await fireEvent.press(screen.getByText('Aktifkan anggaran'))
    await settle()
    expect(post.mock.calls[0]).toEqual([
      '/v1/budgets',
      {
        start_date: '2027-01-25T12:00:00Z',
        end_date: '2027-02-24T12:00:00Z',
        expected_income: 8_000_000,
        savings_commitment: 800_000,
        minimum_buffer: 400_000,
        source: 'manual',
        allocations: { food: 2_400_000 },
      },
    ])
    expect(post.mock.calls[1][0]).toBe('/v1/budgets/b1/activate')
  })
})

describe('the offer on Beranda', () => {
  it.each([
    ['after a budget that ended', { ...next, previous_end: '2026-12-24' }, true],
    ['not without an earlier budget', next, false],
    ['not when it cannot be loaded', failure(), false],
  ])('%s', async (_, proposal, offered) => {
    serve(proposal)
    await renderScreen(<NextBudgetNote />)
    expect(texts().includes('Siapkan anggaran baru')).toBe(offered)
  })
})
