import { useEffect } from 'react'
import { AppState, Platform } from 'react-native'
import { focusManager, type QueryClient } from '@tanstack/react-query'
import { refreshFigures } from '../api/refreshFigures'
import { checkDay } from './today'

const DAY_CHECK_MS = 30_000

/**
 * Refetches what is on screen when the app returns to the foreground, and when
 * the calendar day changes while it is open: every daily figure depends on both.
 */
export function useFreshFigures(queryClient: QueryClient) {
  useEffect(() => {
    const refreshOnNewDay = () => {
      if (checkDay()) void refreshFigures(queryClient)
    }
    refreshOnNewDay()
    const timer = setInterval(refreshOnNewDay, DAY_CHECK_MS)
    const subscription = AppState.addEventListener('change', (status) => {
      if (status === 'active') checkDay()
      // Going from unfocused to focused refetches every query on screen.
      if (Platform.OS !== 'web') focusManager.setFocused(status === 'active')
    })
    return () => {
      clearInterval(timer)
      subscription.remove()
    }
  }, [queryClient])
}
