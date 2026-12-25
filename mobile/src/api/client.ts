import { create } from 'axios'
import { Platform } from 'react-native'
import { APP_HEADERS } from './appHeaders'
import { REQUEST_TIMEOUT_MS, resolveBaseUrl } from './baseUrl'
import { installAuthInterceptors } from './refreshInterceptor'

// EXPO_PUBLIC_API_URL is for every platform; the other two are for local work on
// one of them. 10.0.2.2 is the Android emulator's alias for the host machine.
const isAndroid = Platform.OS === 'android'
const baseUrl = resolveBaseUrl(
  process.env.EXPO_PUBLIC_API_URL ||
    (isAndroid ? process.env.EXPO_PUBLIC_API_URL_REAL : process.env.EXPO_PUBLIC_API_URL_EMU),
  isAndroid ? 'http://10.0.2.2:8080' : 'http://localhost:8080',
  __DEV__,
)

export const api = create({ baseURL: baseUrl, headers: APP_HEADERS, timeout: REQUEST_TIMEOUT_MS })
installAuthInterceptors(api, baseUrl)

export type { components, operations } from './generated/types'
