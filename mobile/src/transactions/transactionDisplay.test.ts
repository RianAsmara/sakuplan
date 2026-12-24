import { balanceEffect, formatSignedRupiah, transactionTitle, transactionTypeMeta } from './transactionDisplay'

const credit = { account_id: 'a', direction: 'credit' as const, amount: 50_000 }
const debit = { ...credit, direction: 'debit' as const }
const amount = 50_000

it.each([
  ['income', 'Pemasukan', '$terjaga'],
  ['expense', 'Pengeluaran', '$tinta'],
  ['transfer', 'Transfer', '$kulit'],
  ['adjustment', 'Penyesuaian', '$kulit'],
  ['reversal', 'Pembatalan', '$peringatan'],
] as const)('labels %s', (type, label, color) => {
  expect(transactionTypeMeta(type)).toEqual({ label, color })
})

it.each([
  ['income', [credit], '+Rp50.000', null],
  ['expense', [debit], '-Rp50.000', null],
  ['transfer', [debit, { ...credit, account_id: 'b' }], 'Rp50.000', null],
  ['adjustment', [credit], '+Rp50.000', 'saldo bertambah'],
  ['adjustment', [debit], '-Rp50.000', 'saldo berkurang'],
  ['reversal', [credit], '+Rp50.000', 'saldo bertambah'],
  ['reversal', [credit, { ...debit, account_id: 'b' }], 'Rp50.000', null],
] as const)('shows which way the balance goes for %s (%#)', (type, entries, figure, effect) => {
  expect(formatSignedRupiah({ amount, entries: [...entries] })).toBe(figure)
  expect(balanceEffect({ type, entries: [...entries] })).toBe(effect)
})

it('names a transaction by its note, and a goal contribution in Indonesian', () => {
  expect(transactionTitle({ type: 'expense', note: ' Kopi ' })).toBe('Kopi')
  expect(transactionTitle({ type: 'adjustment', reason: 'debit:Selisih' })).toBe('Penyesuaian')
  expect(
    transactionTitle({
      type: 'adjustment',
      note: 'saving goal contribution',
      reason: 'debit:saving_goal_contribution',
    }),
  ).toBe('Setor ke target tabungan')
})
