import { fireEvent, screen } from '@testing-library/react-native'
import SafeToSpendScreen from '../../app/(app)/safe-to-spend'
import { api } from '../api/client'
import { daysAhead, formatDateID } from '../format/date'
import { answer, failure, renderScreen, settle, texts, valueOf } from '../testing/renderScreen'
import { SafeToSpendPanel } from './SafeToSpendPanel'

jest.mock('../api/client', () => ({ api: { get: jest.fn(), post: jest.fn(), delete: jest.fn() } }))
const mockPush = jest.fn()
jest.mock('expo-router', () => ({ useRouter: () => ({ push: mockPush }), router: {} }))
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
const open = (bills: unknown, changes: object = {}) => {
  get.mockImplementation(
    answer({ '/v1/planning/safe-to-spend': { ...safeToSpend, ...changes }, '/v1/bills': bills }),
  )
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

const press = async (name: string) => {
  await fireEvent.press(screen.getByText(name))
  await settle()
}

describe('a salary that is not recorded', () => {
  it('asks for it and opens the income form', async () => {
    await open({ data: [] }, { awaiting_income: true })
    expect(texts()).toContain('Gajimu belum tercatat')
    expect(texts().join(' ')).toContain('sampai gajian berikutnya, jadi masih rendah')
    await press('Catat gaji')
    expect(mockPush).toHaveBeenCalledWith({
      pathname: '/(app)/(tabs)/transactions',
      params: { catat: 'income' },
    })
  })

  it.each([false, undefined])('says nothing when the API answers %s', async (awaiting_income) => {
    await open({ data: [] }, { awaiting_income })
    expect(texts()).not.toContain('Gajimu belum tercatat')
  })
})

describe('the buffer', () => {
  // 21 days are left, today and payday included.
  const payday = formatDateID(daysAhead(new Date(), 20).toISOString())

  it('is released only after saying by how much and until when', async () => {
    await open({ data: [] }, { buffer_released: false })
    ;(api.post as jest.Mock).mockResolvedValue({ data: {} })
    await press('Lepas cadangan')
    expect(texts().join(' ')).toContain('naik Rp500.000')
    expect(texts().join(' ')).toContain(`Berlaku sampai gajian ${payday}`)
    expect(api.post).not.toHaveBeenCalled()
    await press('Lepas cadangan')
    expect(api.post).toHaveBeenCalledWith('/v1/planning/buffer-release')
  })

  it('can be protected again', async () => {
    await open({ data: [] }, { buffer_released: true, minimum_buffer: 0 })
    ;(api.delete as jest.Mock).mockResolvedValue({ data: {} })
    expect(valueOf('Batas aman minimum')).toBe(`Dilepas sampai gajian ${payday}`)
    await press('Sisihkan cadangan lagi')
    expect(api.delete).toHaveBeenCalledWith('/v1/planning/buffer-release')
  })

  it.each([
    ['an older API', {}],
    ['a buffer of zero', { buffer_released: false, minimum_buffer: 0 }],
  ])('is not offered with %s', async (_name, changes) => {
    await open({ data: [] }, changes)
    expect(texts()).not.toContain('Lepas cadangan')
    expect(texts().join(' ')).not.toMatch(/undefined|NaN/)
  })
})
