export function sumAllocations(allocations: Record<string, number>): number {
  return Object.values(allocations).reduce((sum, value) => sum + value, 0)
}

/** What the plan leaves over. `fixedBills` comes from the API and is never left out. */
export function computeUnallocated(plan: {
  expectedIncome: number
  fixedBills: number
  savingsCommitment: number
  minimumBuffer: number
  allocations: Record<string, number>
}): number {
  return (
    plan.expectedIncome -
    plan.fixedBills -
    plan.savingsCommitment -
    plan.minimumBuffer -
    sumAllocations(plan.allocations)
  )
}
