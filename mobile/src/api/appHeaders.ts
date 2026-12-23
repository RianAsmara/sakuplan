import Constants from 'expo-constants'
import { Platform } from 'react-native'
import { androidDeviceLabel, buildUserAgent } from './userAgent'

function appUserAgent(): string | null {
  const appVersion = Constants.expoConfig?.version ?? '0'
  if (Platform.OS === 'android') {
    const { Manufacturer, Model, Release } = Platform.constants
    return buildUserAgent({
      appVersion,
      system: `Android ${Release}`,
      device: androidDeviceLabel(Manufacturer, Model),
    })
  }
  if (Platform.OS === 'ios') {
    return buildUserAgent({
      appVersion,
      system: `iOS ${Platform.Version}`,
      device: Platform.isPad ? 'iPad' : 'iPhone',
    })
  }
  // Browsers own this header and already send a descriptive one.
  return null
}

const userAgent = appUserAgent()

// Every request that creates or rotates a session needs this: the API stores
// the User-Agent of the login, register or refresh call as the session's device.
export const APP_HEADERS: Record<string, string> = userAgent ? { 'User-Agent': userAgent } : {}
