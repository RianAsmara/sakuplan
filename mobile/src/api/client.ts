import { create } from 'axios'
import { Platform } from 'react-native'
import { APP_HEADERS } from './appHeaders'
import { installAuthInterceptors } from './refreshInterceptor'

// 10.0.2.2 is the Android emulator's alias for the host machine. Physical
// devices need the matching variable set to the host's LAN address in .env.
const baseUrl =
  Platform.OS === 'android'
    ? (process.env.EXPO_PUBLIC_API_URL_REAL ?? 'http://10.0.2.2:8080')
    : (process.env.EXPO_PUBLIC_API_URL_EMU ?? 'http://localhost:8080')

export const api = create({ baseURL: baseUrl, headers: APP_HEADERS })
installAuthInterceptors(api, baseUrl)

export type { components, operations } from './generated/types'
