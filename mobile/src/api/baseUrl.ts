/** Long enough for a slow connection, short enough not to leave a form waiting forever. */
export const REQUEST_TIMEOUT_MS = 30_000

/**
 * The API address is fixed when the app is built. Only a development build may
 * fall back to this computer: a released app would look for the API on the phone.
 */
export function resolveBaseUrl(configured: string | undefined, development: string, isDev: boolean): string {
  const url = configured?.trim().replace(/\/+$/, '')
  if (url) return url
  if (isDev) return development
  throw new Error('EXPO_PUBLIC_API_URL was not set when this app was built')
}
