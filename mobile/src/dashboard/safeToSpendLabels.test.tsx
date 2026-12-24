import SafeToSpendScreen from '../../app/(app)/safe-to-spend'
import { api } from '../api/client'
import { answer, failure, renderScreen, texts } from '../testing/renderScreen'
import { SafeToSpendPanel } from './SafeToSpendPanel'

jest.mock('../api/client', () => ({ api: { get: jest.fn() } }))
jest.mock('expo-router', () => ({ useRouter: () => ({ push: jest.fn() }), router: {} }))
jest.mock('react-native-safe-area-context', () =>
  jest.requireActual('react-native-safe-area-context/jest/mock').default,
)

const get = api.get as jest.Mock
const safeToSpend = {
  liquid_balance: 1_000_000,
  upcoming_bills: 0,
  remaining_savings_commitment: 0,
  minimum_buffer: 500_000,
  until_payday: 500_000,
  daily: 23_809,
  days_remaining: 21,
  risk_level: 'healthy',
}
const NO_BILLS = 'Belum ada tagihan aktif'
const open = (bills: unknown) => {
  get.mockImplementation(answer({ '/v1/planning/safe-to-spend': safeToSpend, '/v1/bills': bills }))
  return renderScreen(<SafeToSpendScreen />)
}

describe('safe-to-spend labels', () => {
  it('calls the figure an average, not what is left today', async () => {
    await open({ data: [{ id: 'b' }] })
    expect(texts()).toContain('Rata-rata aman per hari')
    expect(texts()).not.toContain('Aman dibelanjakan hari ini')
    expect(texts()).not.toContain(NO_BILLS)
  })

  it('does not blame the profile for a buffer from the budget, or name only some accounts', async () => {
    await open({ data: [] })
    expect(texts()).not.toContain('Cadangan yang kamu atur di profil')
    expect(texts()).not.toContain('Tunai, bank, dan e-wallet')
  })

  it('says that no bill is entered', async () => {
    await open({ data: [] })
    expect(texts()).toContain(NO_BILLS)
  })

  it('does not claim to know the bills when they did not load', async () => {
    await open(failure())
    expect(texts()).not.toContain(NO_BILLS)
    expect(texts().join(' ')).toContain('Daftar tagihan belum bisa dimuat')
  })

  it('is true when only the buffer is short', async () => {
    await renderScreen(
      <SafeToSpendPanel daily={-9_523} untilPayday={-200_000} daysUntilPayday={20} breakdown={undefined} />,
    )
    expect(texts().join(' ')).not.toContain('tagihan dan tabungan')
    expect(texts()).toContain('Rp200.000')
  })
})
