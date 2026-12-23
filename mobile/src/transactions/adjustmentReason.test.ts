import { adjustmentReason } from './adjustmentReason'

describe('adjustmentReason', () => {
  it('marks only a decrease for the API', () => {
    expect(adjustmentReason('decrease', ' Koreksi ')).toBe('debit:Koreksi')
    expect(adjustmentReason('increase', ' Koreksi ')).toBe('Koreksi')
  })

  it('does not let typed text flip the direction', () => {
    expect(adjustmentReason('increase', 'debit: debit:Koreksi')).toBe('Koreksi')
  })
})
