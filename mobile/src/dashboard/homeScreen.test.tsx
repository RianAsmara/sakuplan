import { act, fireEvent, screen } from '@testing-library/react-native'
import HomeScreen from '../../app/(app)/(tabs)/home'
import { api } from '../api/client'
import { useUnresolvedRequests } from '../api/unresolvedRequests'
import { answer, failure, renderScreen, settle, texts } from '../testing/renderScreen'

jest.mock('../api/client', () => ({ api: { get: jest.fn(), post: jest.fn() } }))
jest.mock('expo-router', () => ({ useRouter: () => ({ push: jest.fn() }), useIsFocused: () => false }))
jest.mock('react-native-safe-area-context', () =>
  jest.requireActual('react-native-safe-area-context/jest/mock').default,
)

const OUTDATED = 'Pembaruan terakhir gagal. Angka yang tampil mungkin sudah tidak sesuai.'
const dashboard = {
  liquid_balance: 1_000_000,
  safe_to_spend_today: 47_619,
  safe_to_spend_until_payday: 1_000_000,
  days_until_payday: 20,
  goals: [],
  top_categories: [{ category_id: 'food', name: 'Makanan', amount: 300_000 }],
}
const routes = {
  '/v1/dashboard': dashboard,
  '/v1/planning/safe-to-spend': failure(),
  '/v1/me': { display_name: 'A', ai_consent: false },
  '/v1/bills': { data: [] },
  '/v1/planning/suggestions': { data: [] },
  '/v1/notifications': { data: [] },
  '/v1/budgets/active': {
    id: 'b', start_date: '2026-08-05T00:00:00Z', end_date: '2026-09-04T00:00:00Z', allocations: [],
  },
  '/v1/reports/cash-flow': { expenses: 300_000, budget_vs_actual: [] },
}
const serve = (changes: object = {}) =>
  (api.get as jest.Mock).mockImplementation(answer({ ...routes, ...changes }))

it('names the period of the largest expenses and says that no bill is entered', async () => {
  serve()
  await renderScreen(<HomeScreen />)
  expect(texts()).toContain('Periode anggaran 5 Agu 2026 sampai 4 Sep 2026')
  expect(texts()).toContain('Belum ada tagihan aktif')
  expect(texts()).toContain('Rata-rata aman per hari')
})

it('says so when over budget cannot be checked', async () => {
  serve({ '/v1/reports/cash-flow': failure() })
  await renderScreen(<HomeScreen />)
  expect(texts().join(' ')).toContain('Gagal memuat pemakaian anggaran')
})

it('warns while older figures stay on screen, until a refresh works', async () => {
  serve()
  const client = await renderScreen(<HomeScreen />)
  expect(texts()).not.toContain(OUTDATED)
  serve({ '/v1/dashboard': failure() })
  await act(() => client.invalidateQueries())
  await settle()
  expect(texts()).toContain('Rp47.619')
  expect(texts()).toContain(OUTDATED)

  serve()
  await fireEvent.press(screen.getByText('Muat ulang'))
  await settle()
  expect(texts()).not.toContain(OUTDATED)
})

it('tells the user to check the history after leaving an unanswered request', async () => {
  serve()
  await renderScreen(<HomeScreen />)
  await act(async () => useUnresolvedRequests.getState().add(['key']))
  expect(texts().join(' ')).toContain('Periksa riwayat di tab Transaksi')
  await fireEvent.press(screen.getByText('Sudah kuperiksa'))
  expect(texts().join(' ')).not.toContain('Periksa riwayat di tab Transaksi')
})

it('asks for the salary when the API is waiting for it', async () => {
  serve({ '/v1/dashboard': { ...dashboard, awaiting_income: true } })
  await renderScreen(<HomeScreen />)
  expect(texts()).toContain('Gajimu belum tercatat')
})

it('says that the figure contains a released buffer', async () => {
  serve({
    '/v1/planning/safe-to-spend': {
      liquid_balance: 1_000_000, upcoming_bills: 0, remaining_savings_commitment: 0, minimum_buffer: 0,
      until_payday: 1_000_000, daily: 47_619, days_remaining: 21, risk_level: 'healthy', buffer_released: true,
    },
  })
  await renderScreen(<HomeScreen />)
  expect(texts()).toContain('Termasuk cadangan yang kamu lepas.')
  expect(texts()).not.toContain('Gajimu belum tercatat')
})
