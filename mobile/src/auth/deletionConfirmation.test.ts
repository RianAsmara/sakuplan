import { isDeletionConfirmed } from './deletionConfirmation'

describe('isDeletionConfirmed', () => {
  it('accepts only the exact word', () => {
    expect(isDeletionConfirmed('HAPUS')).toBe(true)
    expect(isDeletionConfirmed('hapus')).toBe(false)
    expect(isDeletionConfirmed('HAPUS ')).toBe(false)
    expect(isDeletionConfirmed('HAPU')).toBe(false)
    expect(isDeletionConfirmed('')).toBe(false)
  })
})
