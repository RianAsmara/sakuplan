import { fireEvent, screen } from '@testing-library/react-native'
import AccountsScreen from '../../app/(app)/accounts'
import { api } from '../api/client'
import { answer, renderScreen, settle, texts } from '../testing/renderScreen'

jest.mock('../api/client', () => ({ api: { get: jest.fn(), post: jest.fn() } }))
jest.mock('expo-router', () => ({ router: {} }))
jest.mock('react-native-safe-area-context', () =>
  jest.requireActual('react-native-safe-area-context/jest/mock').default,
)

it('adds a further account and returns to the list', async () => {
  ;(api.get as jest.Mock).mockImplementation(
    answer({
      '/v1/accounts': { data: [{ id: 'a', name: 'BCA', type: 'bank', spendable: true }] },
      '/v1/accounts/a/balance': { account_id: 'a', balance: 100_000 },
    }),
  )
  ;(api.post as jest.Mock).mockResolvedValue({ data: {} })
  await renderScreen(<AccountsScreen />)
  await fireEvent.press(screen.getByText('Tambah akun'))
  await fireEvent.changeText(screen.getByPlaceholderText(/Dompet/), 'Celengan')
  await fireEvent.press(screen.getByText('Tabungan'))
  await fireEvent.changeText(screen.getByPlaceholderText('0'), '250000')
  await fireEvent.press(screen.getByText('Simpan akun'))
  await settle()
  expect(api.post).toHaveBeenCalledWith('/v1/accounts', {
    name: 'Celengan',
    type: 'savings',
    currency: 'IDR',
    initial_balance: 250_000,
    spendable: false,
  })
  expect(texts()).toContain('Total saldo semua akun')
})
