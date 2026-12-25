import axios, {
  AxiosHeaders,
  isAxiosError,
  type AxiosError,
  type AxiosInstance,
  type InternalAxiosRequestConfig,
} from 'axios'
import { useAuthStore } from '../auth/store'
import { clearRefreshToken, getRefreshToken, saveRefreshToken } from '../auth/secureTokens'
import { APP_HEADERS } from './appHeaders'
import { REQUEST_TIMEOUT_MS } from './baseUrl'
import type { components } from './generated/types'

type RetryableConfig = InternalAxiosRequestConfig & { _retry?: boolean; _sessionEpoch?: number }

export function shouldAttemptRefresh(status: number | undefined, alreadyRetried: boolean): boolean {
  return status === 401 && !alreadyRetried
}

type RefreshResult =
  | { kind: 'refreshed'; accessToken: string }
  /** The server rejected the refresh token, or there is none: the session is over. */
  | { kind: 'expired' }
  /** No usable answer (offline, timeout, 5xx, 429): the session may still be valid. */
  | { kind: 'unavailable' }
  /** The session ended or changed hands while refreshing. */
  | { kind: 'superseded' }

const currentEpoch = () => useAuthStore.getState().sessionEpoch

async function requestNewSession(baseUrl: string, epoch: number): Promise<RefreshResult> {
  try {
    const refreshToken = await getRefreshToken()
    if (currentEpoch() !== epoch) return { kind: 'superseded' }
    if (!refreshToken) return { kind: 'expired' }
    const { data } = await axios.post<components['schemas']['TokenPair']>(
      `${baseUrl}/v1/auth/refresh`,
      { refresh_token: refreshToken },
      { headers: APP_HEADERS, timeout: REQUEST_TIMEOUT_MS },
    )
    if (currentEpoch() !== epoch) return { kind: 'superseded' }
    await saveRefreshToken(data.refresh_token)
    if (currentEpoch() !== epoch) {
      // The session ended during the write. Take back only our own token, never
      // one that a new login has stored since.
      if ((await getRefreshToken()) === data.refresh_token) await clearRefreshToken()
      return { kind: 'superseded' }
    }
    useAuthStore.getState().setSession(data.access_token, data.user)
    return { kind: 'refreshed', accessToken: data.access_token }
  } catch (error) {
    if (currentEpoch() !== epoch) return { kind: 'superseded' }
    const status = isAxiosError(error) ? error.response?.status : undefined
    const rejected = status !== undefined && status >= 400 && status < 500 && status !== 429
    return { kind: rejected ? 'expired' : 'unavailable' }
  }
}

let pendingRefresh: { epoch: number; result: Promise<RefreshResult> } | null = null

/**
 * Refresh tokens are single use, and the API revokes the whole session when one
 * is used twice. A screen's parallel requests all fail together when the access
 * token expires, so they must share one refresh.
 */
function refreshSession(baseUrl: string, epoch: number): Promise<RefreshResult> {
  if (pendingRefresh?.epoch === epoch) return pendingRefresh.result
  const pending = {
    epoch,
    result: requestNewSession(baseUrl, epoch).finally(() => {
      if (pendingRefresh === pending) pendingRefresh = null
    }),
  }
  pendingRefresh = pending
  return pending.result
}

export function buildRetryConfig(config: RetryableConfig, newAccessToken: string): RetryableConfig {
  const headers = AxiosHeaders.from(config.headers) as AxiosHeaders
  headers.set('Authorization', `Bearer ${newAccessToken}`)
  return { ...config, headers, _retry: true }
}

export function installAuthInterceptors(client: AxiosInstance, baseUrl: string): void {
  client.interceptors.request.use((config: RetryableConfig) => {
    const { accessToken: token, sessionEpoch } = useAuthStore.getState()
    config._sessionEpoch ??= sessionEpoch
    if (token) {
      config.headers.set('Authorization', `Bearer ${token}`)
    }
    return config
  })

  client.interceptors.response.use(
    (response) => response,
    async (error: AxiosError) => {
      const config = error.config as RetryableConfig | undefined
      const alreadyRetried = config?._retry === true
      if (!config || !shouldAttemptRefresh(error.response?.status, alreadyRetried)) {
        return Promise.reject(error)
      }

      // Never replay one user's request in another user's session.
      const epoch = config._sessionEpoch
      if (epoch === undefined || epoch !== currentEpoch()) return Promise.reject(error)

      // A request that left with an older token than the current one only needs a retry.
      const currentToken = useAuthStore.getState().accessToken
      const sentWith = AxiosHeaders.from(config.headers).get('Authorization')
      if (currentToken && sentWith && sentWith !== `Bearer ${currentToken}`) {
        return client(buildRetryConfig(config, currentToken))
      }

      const result = await refreshSession(baseUrl, epoch)
      if (epoch !== currentEpoch()) return Promise.reject(error)
      if (result.kind === 'refreshed') {
        return client(buildRetryConfig(config, result.accessToken))
      }
      if (result.kind === 'expired') {
        await clearRefreshToken()
        useAuthStore.getState().clearSession()
      }
      return Promise.reject(error)
    },
  )
}
