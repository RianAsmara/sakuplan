import type { ReactNode } from 'react'
import { ArrowLeft } from '@tamagui/lucide-icons-2'
import { router } from 'expo-router'
import { XStack } from 'tamagui'
import { DetailTitle, TabTitle } from './primitives'

/** Header of the sub-screens. Bleeds to the edges, so it sits outside `Screen`. */
export function DetailHeader({ title }: { title: string }) {
  return (
    <XStack height={56} alignItems="center" paddingHorizontal={8} backgroundColor="$kertas">
      <XStack
        width={48}
        height={48}
        alignItems="center"
        justifyContent="center"
        borderRadius={24}
        pressStyle={{ backgroundColor: '$tekan' }}
        onPress={() => (router.canGoBack() ? router.back() : router.replace('/(app)/(tabs)/home'))}
        accessibilityRole="button"
        accessibilityLabel="Kembali"
      >
        <ArrowLeft size={22} color="$tinta" />
      </XStack>
      <DetailTitle flex={1} marginLeft={4} accessibilityRole="header">
        {title}
      </DetailTitle>
    </XStack>
  )
}

/** Header of the tab screens other than Beranda, with an optional action. */
export function TabHeader({ title, action }: { title: string; action?: ReactNode }) {
  return (
    <XStack justifyContent="space-between" alignItems="center" minHeight={48} gap="$3">
      <TabTitle flexShrink={1} accessibilityRole="header">
        {title}
      </TabTitle>
      {action}
    </XStack>
  )
}
