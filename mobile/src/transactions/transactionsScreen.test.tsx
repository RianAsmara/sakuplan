import { fireEvent, screen } from '@testing-library/react-native'
import TransactionsScreen from '../../app/(app)/(tabs)/transactions'
import { api } from '../api/client'
import { answer, renderScreen, settle, texts } from '../testing/renderScreen'

let mockParams: { catat?: string } = {}
const mockSetParams = jest.fn()
jest.mock('../api/client', () => ({ api: { get: jest.fn(), post: jest.fn() } }))
jest.mock('expo-router', () => ({
  useRouter: () => ({ setParams: mockSetParams }),
  useLocalSearchParams: () => mockParams,
  router: {},
}))
jest.mock('react-native-safe-area-context', () =>
  jest.requireActual('react-native-safe-area-context/jest/mock').default,
)

beforeEach(() => {
  mockSetParams.mockReset()
  ;(api.get as jest.Mock).mockImplementation(
    answer({
      '/v1/accounts': { data: [{ id: 'a', name: 'BCA', type: 'bank', spendable: true }] },
      '/v1/categories': { data: [{ id: 'salary', name: 'Gaji', kind: 'income' }] },
      '/v1/transactions': { data: [] },
    }),
  )
})

it('opens the income form when another screen asks for it, once', async () => {
  mockParams = { catat: 'income' }
  ;(api.post as jest.Mock).mockResolvedValue({ data: {} })
  await renderScreen(<TransactionsScreen />)
  await fireEvent.changeText(screen.getByPlaceholderText('0'), '5000000')
  await fireEvent.press(screen.getByText('Simpan'))
  await settle()
  expect((api.post as jest.Mock).mock.calls[0][1]).toMatchObject({ type: 'income', amount: 5_000_000 })
  expect(mockSetParams).toHaveBeenCalledWith({ catat: undefined })
})

it('shows the history otherwise', async () => {
  mockParams = {}
  await renderScreen(<TransactionsScreen />)
  expect(texts()).toContain('Belum ada transaksi')
})
