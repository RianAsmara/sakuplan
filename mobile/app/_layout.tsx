import { useEffect } from 'react'
import { Slot } from 'expo-router'
import * as SplashScreen from 'expo-splash-screen'
import { StatusBar } from 'expo-status-bar'
import { Spinner, TamaguiProvider, Theme, YStack } from 'tamagui'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { SafeAreaProvider } from 'react-native-safe-area-context'
import tamaguiConfig from '../tamagui.config'
import { clearCacheOnUserChange } from '../src/auth/clearCacheOnUserChange'
import { useAuthStore } from '../src/auth/store'
import { useHydrateSession } from '../src/auth/useHydrateSession'
import { useFreshFigures } from '../src/time/useFreshFigures'
import { useAppFontsReady } from '../src/theme/fonts'
import { useUpdateChecks } from '../src/updates/useUpdateChecks'

/** On a slow connection, show a spinner rather than a splash that looks frozen. */
const MAX_SPLASH_MS = 4000

void SplashScreen.preventAutoHideAsync()

const queryClient = new QueryClient()
clearCacheOnUserChange(queryClient)

export default function RootLayout() {
  useHydrateSession()
  useFreshFigures(queryClient)
  useUpdateChecks()
  const fontsReady = useAppFontsReady()
  const isHydrating = useAuthStore((state) => state.isHydrating)
  const ready = fontsReady && !isHydrating

  useEffect(() => {
    if (ready) {
      SplashScreen.hide()
      return
    }
    const timer = setTimeout(() => SplashScreen.hide(), MAX_SPLASH_MS)
    return () => clearTimeout(timer)
  }, [ready])

  return (
    <SafeAreaProvider>
      <TamaguiProvider config={tamaguiConfig} defaultTheme="light">
        <Theme name="light">
          <QueryClientProvider client={queryClient}>
            <StatusBar style={ready ? 'dark' : 'light'} />
            {ready ? (
              <Slot />
            ) : (
              <YStack
                flex={1}
                alignItems="center"
                justifyContent="center"
                backgroundColor="$terjagaTua"
                accessibilityLabel="Memuat"
              >
                <Spinner size="large" color="$putih" />
              </YStack>
            )}
          </QueryClientProvider>
        </Theme>
      </TamaguiProvider>
    </SafeAreaProvider>
  )
}
