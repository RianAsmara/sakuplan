import { useEffect } from 'react'
import { AppState } from 'react-native'
import * as Updates from 'expo-updates'

const CHECK_INTERVAL_MS = 10 * 60_000

/**
 * Downloads a new version when the app returns to the foreground. The library
 * itself only looks at a cold start, which on Android can be days apart.
 * Nothing restarts here: the user does that from UpdateNotice, or it applies at
 * the next cold start.
 */
export function useUpdateChecks() {
  useEffect(() => {
    if (__DEV__ || !Updates.isEnabled) return
    let checkedAt = Date.now()
    const subscription = AppState.addEventListener('change', (status) => {
      if (status !== 'active' || Date.now() - checkedAt < CHECK_INTERVAL_MS) return
      checkedAt = Date.now()
      Updates.checkForUpdateAsync()
        .then((result) => (result.isAvailable ? Updates.fetchUpdateAsync() : undefined))
        // Offline or no server: the app keeps running, and the next return tries again.
        .catch(() => undefined)
    })
    return () => subscription.remove()
  }, [])
}
