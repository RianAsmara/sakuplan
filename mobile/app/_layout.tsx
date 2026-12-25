import { useState } from 'react'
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
import { Splash } from '../src/splash/Splash'
import { useFreshFigures } from '../src/time/useFreshFigures'
import { useAppFontsReady } from '../src/theme/fonts'
import { useUpdateChecks } from '../src/updates/useUpdateChecks'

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

  const [opened, setOpened] = useState(false)

  return (
    <SafeAreaProvider>
      <TamaguiProvider config={tamaguiConfig} defaultTheme="light">
        <Theme name="light">
          <QueryClientProvider client={queryClient}>
            <StatusBar style={ready && opened ? 'dark' : 'light'} />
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
            {opened ? null : <Splash ready={ready} onDone={() => setOpened(true)} />}
          </QueryClientProvider>
        </Theme>
      </TamaguiProvider>
    </SafeAreaProvider>
  )
}
