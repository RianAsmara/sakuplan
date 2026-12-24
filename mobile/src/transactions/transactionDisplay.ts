import { formatRupiah } from '../format/money'
import type { components } from '../api/client'

type Transaction = components['schemas']['Transaction']

/** How the API marks the transaction behind a goal contribution. */
const GOAL_CONTRIBUTION = 'debit:saving_goal_contribution'

export function transactionTypeMeta(type: Transaction['type']): { label: string; color: string } {
  switch (type) {
    case 'income':
      return { label: 'Pemasukan', color: '$terjaga' }
    case 'expense':
      // Expense rows render in tinta (default text), not a warning color.
      return { label: 'Pengeluaran', color: '$tinta' }
    case 'transfer':
      return { label: 'Transfer', color: '$kulit' }
    case 'adjustment':
      return { label: 'Penyesuaian', color: '$kulit' }
    case 'reversal':
      return { label: 'Pembatalan', color: '$peringatan' }
  }
}

export function transactionTitle({ type, note, reason }: Pick<Transaction, 'type' | 'note' | 'reason'>): string {
  if (reason === GOAL_CONTRIBUTION) return 'Setor ke target tabungan'
  return note?.trim() || transactionTypeMeta(type).label
}

/** 1 raises the account's balance, -1 lowers it, 0 moves money between two accounts. */
function balanceSign(entries: Transaction['entries']): -1 | 0 | 1 {
  if (entries.length !== 1) return 0
  return entries[0].direction === 'credit' ? 1 : -1
}

export function formatSignedRupiah({ amount, entries }: Pick<Transaction, 'amount' | 'entries'>): string {
  const sign = balanceSign(entries)
  return sign === 1 ? `+${formatRupiah(amount)}` : formatRupiah(sign === -1 ? -amount : amount)
}

/** Says in words what the type alone does not: which way the balance went. */
export function balanceEffect({ type, entries }: Pick<Transaction, 'type' | 'entries'>): string | null {
  const sign = balanceSign(entries)
  if ((type !== 'adjustment' && type !== 'reversal') || sign === 0) return null
  return sign === 1 ? 'saldo bertambah' : 'saldo berkurang'
}
