import { isAxiosError } from 'axios'
import { useAuthStore } from '../auth/store'
import { api } from './client'
import { generateIdempotencyKey } from './idempotencyKey'

interface Attempt {
  key: string
  body: unknown
  startedAt: number
  inFlight: Promise<unknown> | null
}

/** After this long, the same input is a new request rather than a retry. */
const RETRY_WINDOW_MS = 10 * 60_000

const attempts = new Map<string, Attempt>()

/**
 * Posts something that moves money, at most once.
 *
 * When the connection drops, the app cannot know whether the server saved the
 * request. Sending it again with the same Idempotency-Key and the same body is
 * safe; a new key would record it twice. So an attempt without a clear answer is
 * remembered, and the next call with the same `identity` repeats it exactly.
 *
 * `identity` is what makes two submissions the same to the user. Leave out values
 * that differ on each press, such as the current time.
 */
export function postOnce<T>(url: string, body: unknown, identity: unknown = body): Promise<T> {
  const id = JSON.stringify([useAuthStore.getState().sessionEpoch, url, identity])
  const now = Date.now()
  let attempt = attempts.get(id)
  if (!attempt || (!attempt.inFlight && now - attempt.startedAt > RETRY_WINDOW_MS)) {
    attempt = { key: generateIdempotencyKey(), body, startedAt: now, inFlight: null }
    attempts.set(id, attempt)
  }
  attempt.inFlight ??= send<T>(id, attempt, url)
  return attempt.inFlight as Promise<T>
}

async function send<T>(id: string, attempt: Attempt, url: string): Promise<T> {
  try {
    const { data } = await api.post<T>(url, attempt.body, {
      headers: { 'Idempotency-Key': attempt.key },
    })
    attempts.delete(id)
    return data
  } catch (error) {
    if (wasRejected(error)) attempts.delete(id)
    throw error
  } finally {
    attempt.inFlight = null
  }
}

/**
 * The server answered and saved nothing. No answer or a 5xx proves neither, and
 * a 409 can mean that the first try is still being saved.
 */
function wasRejected(error: unknown): boolean {
  const status = isAxiosError(error) ? error.response?.status : undefined
  return status !== undefined && status >= 400 && status < 500 && ![408, 409].includes(status)
}
