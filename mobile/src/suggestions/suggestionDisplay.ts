import type { components } from '../api/client'

type BudgetSuggestion = components['schemas']['BudgetSuggestion']

export function suggestionKindLabel(kind: BudgetSuggestion['kind']): string {
  return kind === 'new' ? 'Belum punya alokasi' : 'Ubah alokasi'
}

/** Count for the Beranda banner and the Anggaran action: hidden (0) without AI consent. */
export function promotedSuggestionCount(
  count: number | undefined,
  aiConsent: boolean | undefined,
): number {
  return aiConsent ? (count ?? 0) : 0
}

export function suggestionErrorMessage(action: 'apply' | 'dismiss', status: number): string {
  if (status === 404) return 'Rekomendasi ini sudah tidak tersedia. Daftar diperbarui.'
  if (status === 409) {
    return action === 'apply'
      ? 'Rekomendasi ini sudah ditangani atau tidak lagi muat di anggaranmu. Daftar diperbarui.'
      : 'Rekomendasi ini sudah ditangani. Daftar diperbarui.'
  }
  return action === 'apply'
    ? 'Gagal menerapkan rekomendasi. Coba lagi.'
    : 'Gagal menolak rekomendasi. Coba lagi.'
}
