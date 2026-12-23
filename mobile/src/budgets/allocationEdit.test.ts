import { allocationErrorMessage, allocationToSave, formatAllocationInput } from './allocationEdit'

describe('formatAllocationInput', () => {
  it('groups digits and strips everything else', () => {
    expect(formatAllocationInput('1250000')).toBe('1.250.000')
    expect(formatAllocationInput('1.250.0009')).toBe('12.500.009')
  })

  it('keeps zero and empty distinct', () => {
    expect(formatAllocationInput('0')).toBe('0')
    expect(formatAllocationInput('')).toBe('')
    expect(formatAllocationInput('abc')).toBe('')
  })
})

describe('allocationToSave', () => {
  it('returns the typed amount', () => {
    expect(allocationToSave('1.250.000', 500000)).toBe(1250000)
  })

  it('accepts zero as a real allocation', () => {
    expect(allocationToSave('0', 500000)).toBe(0)
  })

  it('cancels on empty, unsafe or unchanged values', () => {
    expect(allocationToSave('', 500000)).toBeNull()
    expect(allocationToSave('99999999999999999999', 500000)).toBeNull()
    expect(allocationToSave('500.000', 500000)).toBeNull()
  })
})

describe('allocationErrorMessage', () => {
  it('explains a conflict and stays generic otherwise', () => {
    expect(allocationErrorMessage(409)).toContain('melebihi pemasukan')
    expect(allocationErrorMessage(500)).toBe('Gagal menyimpan alokasi. Coba lagi.')
  })
})
