import { isAxiosError } from 'axios'

// Thrown by mutation hooks in place of a bare Error so components can
// branch on HTTP status (e.g. 409 idempotency/overlap conflicts) via
// `error instanceof ApiError && error.status === 409`.
export class ApiError extends Error {
  status: number
  /** The API's own error code, such as BUDGET_SHORTFALL. */
  code?: string
  details?: unknown
  /** True when the request may have been saved: no answer, or an answer that does not tell. */
  outcomeUnknown: boolean

  constructor(message: string, status: number, body?: { code?: string; details?: unknown }) {
    super(message)
    this.code = body?.code
    this.details = body?.details
    this.name = 'ApiError'
    this.status = status
    this.outcomeUnknown = status >= 500 || status === 408
  }
}

// Extracts the HTTP status from a caught axios error, falling back to
// `fallbackStatus` for non-axios errors or responses with no status
// (network failures, timeouts).
export function statusFromError(error: unknown, fallbackStatus = 500): number {
  return isAxiosError(error) ? (error.response?.status ?? fallbackStatus) : fallbackStatus
}

/** The `error` object of the API's response, if there was one. */
export function errorBody(error: unknown): { code?: string; details?: unknown } | undefined {
  return isAxiosError(error) ? error.response?.data?.error : undefined
}

export function isOutcomeUnknown(error: unknown): boolean {
  return error instanceof ApiError ? error.outcomeUnknown : error != null
}

/** Only true where pressing again repeats the same request, sent with `postOnce`. */
export const OUTCOME_UNKNOWN =
  'Belum ada jawaban yang jelas dari server, jadi belum pasti tersimpan atau tidak. Coba lagi dari sini: tidak akan tercatat dua kali. Kalau halaman ini ditutup, periksa riwayat transaksi dulu sebelum mencatatnya lagi.'

/** What to tell the user when a request that moves money failed. */
export function moneyErrorMessage(error: unknown, rejected: string): string {
  return isOutcomeUnknown(error) ? OUTCOME_UNKNOWN : rejected
}
