import { fireEvent, screen } from '@testing-library/react-native'
import AccountsScreen from '../../app/(app)/accounts'
import { api } from '../api/client'
import { answer, failure, renderScreen, settle, texts } from '../testing/renderScreen'
import { deletionEffect } from './deletionEffect'

jest.mock('../api/client', () => ({ api: { get: jest.fn(), post: jest.fn(), put: jest.fn() } }))
jest.mock('expo-router', () => ({ router: {} }))
jest.mock('react-native-safe-area-context', () =>
  jest.requireActual('react-native-safe-area-context/jest/mock').default,
)

const cash = { id: 'cash', name: 'Dompet', type: 'cash', spendable: true, initial_balance: 1_000_000 }
const gopay = { id: 'gopay', name: 'GoPay', type: 'ewallet', spendable: true, initial_balance: 550_000 }
const internet = { id: 'b', name: 'Internet', amount: 100_000, active: true, account_id: 'gopay' }

function serve({ accounts = [cash, gopay], deleted = [] as object[], bills = [internet] as object[], balance = 500_000 } = {}) {
  ;(api.get as jest.Mock).mockImplementation(
    answer({
      '/v1/accounts': { data: accounts },
      '/v1/accounts?include_archived=true': { data: [...accounts, ...deleted] },
      '/v1/accounts/cash/balance': { account_id: 'cash', balance: 1_000_000 },
      '/v1/accounts/gopay/balance': { account_id: 'gopay', balance },
      '/v1/bills': { data: bills },
    }),
  )
}

beforeEach(() => {
  jest.clearAllMocks()
  ;(api.post as jest.Mock).mockResolvedValue({ data: {} })
  ;(api.put as jest.Mock).mockResolvedValue({ data: {} })
})

const press = async (text: string) => {
  await fireEvent.press(screen.getByText(text))
  await settle()
}
/** The last one is the button; the first asks. */
const confirm = async () => {
  await fireEvent.press(screen.getAllByText('Hapus akun').at(-1)!)
  await settle()
}

it('moves the money and the bills only after the user chose where', async () => {
  serve()
  await renderScreen(<AccountsScreen />)
  await press('GoPay')
  await press('Hapus akun')
  await confirm()
  expect(api.post).not.toHaveBeenCalled()

  await press('Tidak dipindahkan')
  expect(texts()).toContain('Angka aman belanja sampai gajian berkurang Rp500.000.')
  await press('Pindahkan ke Dompet')
  expect(texts()).toContain('Angka aman belanja sampai gajian tidak berubah.')
  await confirm()
  expect(api.post).not.toHaveBeenCalled() // the bill has no payer yet
  await press('Dompet')
  await confirm()
  expect(api.post).toHaveBeenCalledWith('/v1/accounts/gopay/archive', {
    expected_balance: 500_000,
    move_balance_to_account_id: 'cash',
    move_bills_to_account_id: 'cash',
  })
  expect(texts()).toContain('Total saldo semua akun')
})

it('leaves the money when the user says so', async () => {
  serve({ bills: [] })
  await renderScreen(<AccountsScreen />)
  await press('GoPay')
  await press('Hapus akun')
  await press('Tidak dipindahkan')
  await confirm()
  expect(api.post).toHaveBeenCalledWith('/v1/accounts/gopay/archive', { expected_balance: 500_000 })
})

it('does not delete the only account that pays a bill', async () => {
  serve({ accounts: [gopay], balance: 0 })
  await renderScreen(<AccountsScreen />)
  await press('GoPay')
  await press('Hapus akun')
  await confirm()
  expect(api.post).not.toHaveBeenCalled()
  expect(texts().join(' ')).toContain('Internet dibayar dari akun ini.')
})

it('explains a balance that changed meanwhile', async () => {
  serve({ bills: [] })
  ;(api.post as jest.Mock).mockRejectedValue(failure(409))
  await renderScreen(<AccountsScreen />)
  await press('GoPay')
  await press('Hapus akun')
  await press('Tidak dipindahkan')
  await confirm()
  expect(texts().join(' ')).toContain('saldo atau tagihannya baru berubah')
})

it('corrects the opening balance and shows the balance that follows', async () => {
  serve()
  await renderScreen(<AccountsScreen />)
  await press('GoPay')
  await fireEvent.changeText(screen.getByDisplayValue('550.000'), '750000')
  // 500,000 now + (750,000 - 550,000)
  expect(texts().join(' ')).toContain('Saldo sekarang menjadi Rp700.000.')
  await fireEvent.changeText(screen.getByDisplayValue('GoPay'), ' GoPay Rian ')
  await press('Simpan perubahan')
  expect(api.put).toHaveBeenCalledWith('/v1/accounts/gopay', {
    name: 'GoPay Rian',
    type: 'ewallet',
    initial_balance: 750_000,
    spendable: true,
  })
})

it('stops counting an account that becomes savings', async () => {
  serve()
  await renderScreen(<AccountsScreen />)
  await press('GoPay')
  await press('Tabungan')
  await press('Simpan perubahan')
  expect(api.put).toHaveBeenCalledWith('/v1/accounts/gopay', expect.objectContaining({ type: 'savings', spendable: false }))
})

it('brings a deleted account back, also when no other is left', async () => {
  serve({ accounts: [], deleted: [{ ...gopay, archived_at: '2026-08-05T02:00:00Z' }] })
  await renderScreen(<AccountsScreen />)
  await press('Kembalikan')
  expect(api.post).toHaveBeenCalledWith('/v1/accounts/gopay/restore')
})

it.each([
  [500_000, true, undefined, 'berkurang Rp500.000'],
  [500_000, false, undefined, 'tidak berubah'],
  [500_000, true, { spendable: true }, 'tidak berubah'],
  [500_000, true, { spendable: false }, 'berkurang Rp500.000'],
  [500_000, false, { spendable: true }, 'bertambah Rp500.000'],
  [-50_000, true, undefined, 'bertambah Rp50.000'],
])('says what deleting %d (spendable %s) to %j does', (balance, spendable, to, expected) => {
  expect(deletionEffect(balance, spendable, to)).toContain(expected)
})
