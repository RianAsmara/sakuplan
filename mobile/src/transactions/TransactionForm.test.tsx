import { fireEvent, screen } from '@testing-library/react-native'
import { api } from '../api/client'
import { useUnresolvedRequests } from '../api/unresolvedRequests'
import { answer, failure, renderScreen, settle, texts } from '../testing/renderScreen'
import { TransactionForm } from './TransactionForm'

jest.mock('../api/client', () => ({ api: { get: jest.fn(), post: jest.fn() } }))
jest.mock('expo-router', () => ({ useRouter: () => ({ push: jest.fn() }), router: {} }))

const post = api.post as jest.Mock
const bank = { id: 'bank', name: 'BCA', type: 'bank', spendable: true }
const savings = { id: 'savings', name: 'Celengan', type: 'savings', spendable: false }
const press = async (name: string) => {
  await fireEvent.press(screen.getAllByText(name).at(-1)!)
  await settle()
}

function open(accounts: unknown[]) {
  ;(api.get as jest.Mock).mockImplementation(
    answer({
      '/v1/accounts': { data: accounts },
      '/v1/categories': { data: [{ id: 'food', name: 'Makanan', kind: 'expense' }] },
    }),
  )
  return renderScreen(<TransactionForm onClose={jest.fn()} />)
}

beforeEach(() => {
  post.mockReset()
  useUnresolvedRequests.getState().dismiss()
})

it.each([
  ['to savings', 'BCA', 'Celengan', 'bank', 'savings'],
  ['from savings', 'Celengan', 'BCA', 'savings', 'bank'],
])('transfers money %s', async (_name, from, to, account_id, destination_account_id) => {
  post.mockResolvedValue({ data: {} })
  await open([bank, savings])
  await press('Transfer')
  await fireEvent.changeText(screen.getByPlaceholderText('0'), '250000')
  await fireEvent.press(screen.getAllByText(from)[0])
  await press(to)
  await press('Simpan')
  expect(post.mock.calls[0][1]).toMatchObject({
    type: 'transfer',
    amount: 250_000,
    account_id,
    destination_account_id,
  })
})

it('needs two accounts for a transfer', async () => {
  await open([bank])
  expect(texts()).not.toContain('Transfer')
})

it('does not keep a savings account selected when switching to an expense', async () => {
  await open([bank, { id: 'wallet', name: 'Dompet', type: 'cash', spendable: true }, savings])
  await press('Transfer')
  await fireEvent.press(screen.getAllByText('Celengan')[0])
  await press('Pengeluaran')
  await fireEvent.changeText(screen.getByPlaceholderText('0'), '1000')
  await press('Simpan')
  expect(texts()).not.toContain('Celengan')
  expect(post).not.toHaveBeenCalled()
})

describe('when the answer is lost', () => {
  beforeEach(async () => {
    post.mockRejectedValueOnce(failure())
    await open([bank])
    await fireEvent.changeText(screen.getByPlaceholderText('0'), '20000')
    await press('Simpan')
  })

  it('locks the form and repeats exactly the same request', async () => {
    expect(screen.queryByPlaceholderText('0')).toBeNull()
    expect(texts().join(' ')).toContain('periksa riwayat transaksi')
    post.mockResolvedValueOnce({ data: {} })
    await press('Coba lagi')
    expect(post.mock.calls[1]).toEqual(post.mock.calls[0])
  })

  it('leaves a warning behind when the form is left', async () => {
    await screen.unmount()
    expect(useUnresolvedRequests.getState().keys).toHaveLength(1)
  })

  it('lets the user correct the form when the retry is rejected', async () => {
    post.mockRejectedValueOnce(failure(400))
    await press('Coba lagi')
    expect(screen.getByPlaceholderText('0').props.value).toBe('20.000')
    await screen.unmount()
    expect(useUnresolvedRequests.getState().keys).toHaveLength(0)
  })
})
