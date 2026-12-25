import { fireEvent, screen } from '@testing-library/react-native'
import BudgetsScreen from '../../app/(app)/(tabs)/budgets'
import { api } from '../api/client'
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

async function fill(income: string, savings: string, button: string) {
  await renderScreen(<BudgetsScreen />)
  await fireEvent.press(screen.getByText('Buat anggaran'))
  const fields = screen.getAllByPlaceholderText('0')
  await fireEvent.changeText(fields[0], income)
  await fireEvent.changeText(fields[1], savings)
  await fireEvent.press(screen.getByText(button))
  await settle()
}

beforeEach(() => {
  post.mockReset()
  ;(api.get as jest.Mock).mockReset().mockImplementation(
    answer({
      '/v1/budgets/active': failure(404),
      '/v1/me': { minimum_buffer: 0, payday: 25, ai_consent: false },
      '/v1/categories': { data: [{ id: 'food', name: 'Makanan', kind: 'expense' }] },
      '/v1/planning/suggestions': { data: [] },
    }),
  )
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
      expect.arrayContaining(['Tagihan bulan ini', '-Rp1.000.000', '-Rp800.000', '-Rp3.200.000']),
    )
    expect(valueOf('Belum dialokasikan')).toBe('Rp0')
  })

  it('asks the API for the bills when the user fills it in', async () => {
    // 5.000.000 - 1.000.000 bills - 500.000 savings = 3.500.000; no allocation is filled in.
    post.mockResolvedValue({ data: recommendation })
    await fill('5000000', '500000', 'Isi sendiri')
    expect(texts()).toContain('-Rp1.000.000')
    expect(valueOf('Belum dialokasikan')).toBe('Rp3.500.000')
  })

  it('shows the shortfall and keeps the savings typed when bills exceed the income', async () => {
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

  it('shows no remainder, but goes on, when an older API does not send the bills', async () => {
    post.mockResolvedValue({ data: { ...recommendation, fixed_bills: undefined } })
    await fill('5000000', '', 'Hitung saran alokasi')
    expect(valueOf('Tagihan bulan ini')).toBe('Belum diketahui')
    expect(valueOf('Belum dialokasikan')).toBe('Belum diketahui')
    expect(texts().join(' ')).not.toContain('NaN')
    await fireEvent.press(screen.getByText('Lanjut'))
    expect(texts()).toContain('Aktifkan anggaran')
    expect(valueOf('Belum dialokasikan')).toBe('Belum diketahui')
  })

  it('shows no figure without bills when the request fails', async () => {
    post.mockRejectedValue(failure())
    await fill('5000000', '', 'Isi sendiri')
    expect(texts().join(' ')).toContain('Tagihan bulan ini belum bisa dimuat')
    expect(texts()).not.toContain('Belum dialokasikan')
  })
})
