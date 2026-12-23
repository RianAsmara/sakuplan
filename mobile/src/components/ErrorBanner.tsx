import type { ReactNode } from 'react'
import { YStack } from 'tamagui'
import { BodyS } from './primitives'

/** An action failed. Sits next to the control that caused it. */
export function ErrorBanner({ children }: { children: ReactNode }) {
  return (
    <YStack
      backgroundColor="$peringatanMuda"
      borderRadius={10}
      paddingHorizontal={14}
      paddingVertical={12}
      accessibilityRole="alert"
    >
      <BodyS color="$peringatan">{children}</BodyS>
    </YStack>
  )
}
