import { isAxiosError } from 'axios'

// Thrown by mutation hooks in place of a bare Error so components can
// branch on HTTP status (e.g. 409 idempotency/overlap conflicts) via
// `error instanceof ApiError && error.status === 409`.
export class ApiError extends Error {
  status: number
  /** The API's own error code, such as BUDGET_SHORTFALL. */
  code?: string
  details?: unknown

  constructor(message: string, status: number, body?: { code?: string; details?: unknown }) {
    super(message)
    this.code = body?.code
    this.details = body?.details
    this.name = 'ApiError'
    this.status = status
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

/**
 * What to tell the user when a request that moves money failed. Only valid for
 * requests sent with `postOnce`, which makes repeating them safe.
 */
export function moneyErrorMessage(error: unknown, rejected: string): string {
  const status = error instanceof ApiError ? error.status : 500
  return status >= 500 || status === 408
    ? 'Belum ada jawaban dari server. Coba lagi; tidak akan tercatat dua kali.'
    : rejected
}
