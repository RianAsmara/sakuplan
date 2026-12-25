import { fireEvent, screen } from '@testing-library/react-native'
import BillsScreen from '../../app/(app)/bills'
import { api } from '../api/client'
import { answer, failure, renderScreen, settle, texts, touch } from '../testing/renderScreen'
import { addMonths, endOfMonth, formatDateID, fromDateOnly, toDateOnly } from '../format/date'
import { TransactionListItem } from '../transactions/TransactionListItem'
import { billPaymentAttempts } from './billPaymentAttempts'

jest.mock('../api/client', () => ({ api: { get: jest.fn(), post: jest.fn(), patch: jest.fn() } }))
jest.mock('expo-router', () => ({ useRouter: () => ({ push: jest.fn() }), router: {} }))
jest.mock('react-native-safe-area-context', () =>
  jest.requireActual('react-native-safe-area-context/jest/mock').default,
)

const post = api.post as jest.Mock
const patch = api.patch as jest.Mock
const bill = { id: 'kos', name: 'Kos', amount: 900_000, next_due_date: toDateOnly(new Date()), active: true }
const press = async (name: string) => {
  await fireEvent.press(screen.getByText(name))
  await settle()
}
const listBills = (data: unknown[]) =>
  (api.get as jest.Mock).mockImplementation(
    answer({
      '/v1/bills': { data },
      '/v1/accounts': {
        data: [
          { id: 'bank', name: 'BCA', spendable: true },
          { id: 'savings', name: 'Celengan', spendable: false },
        ],
      },
      '/v1/categories': { data: [{ id: 'home', name: 'Tempat Tinggal', kind: 'expense' }] },
    }),
  )

beforeEach(() => {
  post.mockReset()
  patch.mockReset()
  billPaymentAttempts.clear()
  listBills([bill])
})

// Day 31 falls on the last day of every month, so it is never overdue this month.
const thisMonth = toDateOnly(endOfMonth(new Date()))
const nextMonth = toDateOnly(endOfMonth(addMonths(new Date(), 1)))
const lastMonth = toDateOnly(endOfMonth(addMonths(new Date(), -1)))
const label = (date: string) => formatDateID(fromDateOnly(date).toISOString())
const NOT_YET = 'Belum'

const fillBill = async () => {
  await press('Tambah tagihan')
  await fireEvent.changeText(screen.getByPlaceholderText(/Listrik/), 'Kos')
  await fireEvent.changeText(screen.getByPlaceholderText('0'), '900000')
  await fireEvent.changeText(screen.getByDisplayValue(''), '31')
  await press('Tempat Tinggal')
  await press('BCA')
}
const saveBill = async (...answers: string[]) => {
  await fillBill()
  for (const answer of answers) await press(answer)
  await press('Simpan tagihan')
}

describe('adding a bill', () => {
  beforeEach(() => listBills([]))

  it.each([
    ['nothing is paid yet', ['Tidak', NOT_YET], thisMonth],
    ['the next one is paid', ['Tidak', 'Sudah'], nextMonth],
    ['one is overdue', ['Ya', label(lastMonth)], lastMonth],
  ])('starts at the first unpaid due date when %s', async (_name, answers, first_due_date) => {
    post.mockResolvedValue({ data: { ...bill, due_day: 31, first_due_date } })
    await renderScreen(<BillsScreen />)
    await saveBill(...answers)
    expect(post).toHaveBeenCalledWith('/v1/bills', {
      name: 'Kos',
      amount: 900_000,
      due_day: 31,
      frequency: 'monthly',
      category_id: 'home',
      account_id: 'bank',
      reminder_days: 3,
      first_due_date,
    })
    expect(texts()).toContain('Belum ada tagihan berulang')
  })

  it.each([[[]], [['Tidak']], [['Ya']]])('waits for the answers about earlier payments: %j', async (answers) => {
    await renderScreen(<BillsScreen />)
    await saveBill(...answers)
    expect(post).not.toHaveBeenCalled()
  })

  it('says so when an older API did not record what is overdue', async () => {
    post.mockResolvedValue({ data: { ...bill, due_day: 31 } })
    await renderScreen(<BillsScreen />)
    await saveBill('Ya', label(lastMonth))
    expect(texts().join(' ')).toContain('tunggakannya belum disisihkan')
    await press('Lihat daftar tagihan')
    expect(texts()).toContain('Belum ada tagihan berulang')
  })

  it('accepts an older API when it starts where it was asked to', async () => {
    post.mockResolvedValue({ data: { ...bill, due_day: 31 } })
    await renderScreen(<BillsScreen />)
    await saveBill('Tidak', NOT_YET)
    expect(texts()).toContain('Belum ada tagihan berulang')
  })

  it('sends the user to the list when it is unclear whether the bill was saved', async () => {
    post.mockRejectedValue(failure())
    await renderScreen(<BillsScreen />)
    await saveBill('Tidak', NOT_YET)
    expect(texts()).not.toContain('Simpan tagihan')
    await press('Lihat daftar tagihan')
    expect(post).toHaveBeenCalledTimes(1)
  })
})

it('says what happens to the reserved money before stopping a bill', async () => {
  patch.mockResolvedValue({ data: { ...bill, active: false } })
  await renderScreen(<BillsScreen />)
  await press('Hentikan tagihan')
  expect(texts().join(' ')).toContain('tidak lagi disisihkan')
  expect(patch).not.toHaveBeenCalled()
  await press('Hentikan tagihan')
  expect(patch).toHaveBeenCalledWith('/v1/bills/kos', { active: false })
})

it('takes a touch on the words themselves', async () => {
  patch.mockResolvedValue({ data: { ...bill, active: false } })
  await renderScreen(<BillsScreen />)
  await touch('Hentikan tagihan')
  expect(texts().join(' ')).toContain('tidak lagi disisihkan')
  await touch('Hentikan tagihan')
  expect(patch).toHaveBeenCalledWith('/v1/bills/kos', { active: false })
})

describe('paying without an answer', () => {
  const sentKeys = () =>
    post.mock.calls.filter(([url]) => url.includes('/occurrences')).map(([, , config]) => config.headers['Idempotency-Key'])

  it('repeats the payment itself, not the next due date', async () => {
    post.mockRejectedValueOnce(failure())
    await renderScreen(<BillsScreen />)
    // It was saved: the list moves on to another due date.
    listBills([{ ...bill, next_due_date: '2020-01-31' }])
    await press('Tandai lunas')
    expect(texts().join(' ')).toContain('belum pasti Kos sudah ditandai lunas')
    await press('Tandai lunas')
    expect(post).toHaveBeenCalledTimes(1)

    post.mockResolvedValueOnce({ data: { transaction_id: 't' } })
    await press('Coba lagi')
    expect(post.mock.calls[1]).toEqual(post.mock.calls[0])
    expect(texts()).toContain('Kos ditandai lunas.')
  })

  it('is a new request after a reversal', async () => {
    post.mockRejectedValueOnce(failure())
    await renderScreen(<BillsScreen />)
    await press('Tandai lunas')
    await screen.unmount()

    post.mockResolvedValue({ data: { transaction_id: 't' } })
    await renderScreen(
      <TransactionListItem
        transaction={{
          id: 't', type: 'expense', amount: 900_000, note: 'Bayar Kos', occurred_at: '2026-08-05T03:00:00Z',
          created_at: '2026-08-05T03:00:00Z', entries: [{ account_id: 'bank', direction: 'debit', amount: 900_000 }],
        }}
        categoriesById={new Map()}
        accountsById={new Map()}
      />,
    )
    await press('Bayar Kos')
    await fireEvent.changeText(screen.getByPlaceholderText('Alasan pembatalan'), 'Salah')
    await press('Batalkan transaksi')
    await screen.unmount()

    await renderScreen(<BillsScreen />)
    await press('Tandai lunas')
    expect(sentKeys()).toHaveLength(2)
    expect(sentKeys()[1]).not.toBe(sentKeys()[0])
  })
})
