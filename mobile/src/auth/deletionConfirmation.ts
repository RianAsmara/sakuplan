export const DELETION_CONFIRMATION = 'HAPUS'

/** Exact match, as the API requires: no trimming, no case folding. */
export function isDeletionConfirmed(input: string): boolean {
  return input === DELETION_CONFIRMATION
}
