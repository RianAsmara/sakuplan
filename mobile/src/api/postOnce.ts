import { isAxiosError } from 'axios'
import { api } from './client'
import { ApiError, errorBody, statusFromError } from './errors'
import { generateIdempotencyKey } from './idempotencyKey'
import { useUnresolvedRequests } from './unresolvedRequests'

interface Attempt {
  key: string
  body: unknown
  /** An earlier try got no clear answer, so it may have been saved. */
  unclear: boolean
  inFlight: Promise<unknown> | null
}

/** The money requests of one open form that have no clear answer yet. */
export type Attempts = Map<string, Attempt>

/**
 * Posts something that moves money, at most once for as long as `attempts` lives.
 *
 * When the connection drops, the app cannot know whether the server saved the
 * request. Sending it again with the same Idempotency-Key and the same body is
 * safe; a new key would record it twice. So an attempt without a clear answer is
 * repeated exactly, however late, even when `body` has changed since.
 *
 * `attempts` belongs to one open form: what is entered in a form opened later is
 * another request, also when it looks the same. `identity` separates the
 * requests of one form.
 */
export function postOnce<T>(
  attempts: Attempts,
  url: string,
  body: unknown,
  identity: string = url,
): Promise<T> {
  let attempt = attempts.get(identity)
  if (!attempt) {
    attempt = { key: generateIdempotencyKey(), body, unclear: false, inFlight: null }
    attempts.set(identity, attempt)
  }
  attempt.inFlight ??= send<T>(attempts, identity, attempt, url)
  return attempt.inFlight as Promise<T>
}

async function send<T>(attempts: Attempts, identity: string, attempt: Attempt, url: string): Promise<T> {
  const forget = () => {
    if (attempts.get(identity) === attempt) attempts.delete(identity)
  }
  try {
    const { data } = await api.post<T>(url, attempt.body, {
      headers: { 'Idempotency-Key': attempt.key },
    })
    forget()
    useUnresolvedRequests.getState().resolve(attempt.key)
    return data
  } catch (error) {
    attempt.unclear = !provesNotSaved(error, attempt.unclear)
    if (!attempt.unclear) forget()
    const failure = new ApiError('money_request_failed', statusFromError(error), errorBody(error))
    failure.outcomeUnknown = attempt.unclear
    throw failure
  } finally {
    attempt.inFlight = null
  }
}

/**
 * The server answered and saved nothing. No answer or a 5xx proves neither.
 *
 * After an unclear try there is one more question: a refusal at the door (401,
 * 403, 429) says nothing about the earlier try, and a 409 can mean that it is
 * still being saved.
 */
function provesNotSaved(error: unknown, unclearBefore: boolean): boolean {
  const status = isAxiosError(error) ? error.response?.status : undefined
  if (status === undefined || status < 400 || status >= 500 || status === 408) return false
  return !unclearBefore || ![401, 403, 409, 429].includes(status)
}

/**
 * Call when the form of `attempts` goes away. Nothing can repeat its requests
 * after that, so the app warns the user to look at the history first.
 */
export function leaveAttempts(attempts: Attempts) {
  const keys = [...attempts.values()]
    .filter((attempt) => attempt.unclear || attempt.inFlight)
    .map((attempt) => attempt.key)
  if (keys.length > 0) useUnresolvedRequests.getState().add(keys)
}
