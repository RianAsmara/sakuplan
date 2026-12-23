import type { ReactNode } from 'react'
import { YStack } from 'tamagui'
import { BodyS } from './primitives'

export function ErrorBanner({ children }: { children: ReactNode }) {
  return (
    <YStack
      backgroundColor="$peringatanFill"
      borderLeftWidth={3}
      borderLeftColor="$peringatan"
      borderRadius="$1.5"
      paddingHorizontal="$3"
      paddingVertical="$2.5"
      accessibilityRole="alert"
    >
      <BodyS color="$tinta">{children}</BodyS>
    </YStack>
  )
}
