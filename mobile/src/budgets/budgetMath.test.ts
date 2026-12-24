import { computeUnallocated, sumAllocations } from './budgetMath'

describe('sumAllocations', () => {
  it('sums all values in the allocation map', () => {
    expect(sumAllocations({ a: 100000, b: 250000 })).toBe(350000)
    expect(sumAllocations({})).toBe(0)
  })
})

describe('computeUnallocated', () => {
  const nothing = { fixedBills: 0, savingsCommitment: 0, minimumBuffer: 0, allocations: {} }

  it('subtracts bills, savings, buffer and allocations', () => {
    expect(
      computeUnallocated({
        expectedIncome: 5_000_000,
        fixedBills: 1_000_000,
        savingsCommitment: 500_000,
        minimumBuffer: 300_000,
        allocations: { food: 1_000_000, transport: 500_000 },
      }),
    ).toBe(1_700_000)
  })

  it('goes negative when bills alone exceed the income', () => {
    expect(computeUnallocated({ ...nothing, expectedIncome: 3_000_000, fixedBills: 3_500_000 })).toBe(-500_000)
  })
})
