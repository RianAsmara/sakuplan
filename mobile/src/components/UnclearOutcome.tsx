import type { ReactNode } from 'react'
import { XStack, YStack } from 'tamagui'
import { ErrorBanner } from './ErrorBanner'
import { ButtonLabel, PrimaryButton, SecondaryButton } from './primitives'

/**
 * Takes the place of a form whose request may or may not have been saved, so that
 * nothing can be changed before that is clear. Leave out `onRetry` where sending
 * the request again could save it twice.
 */
export function UnclearOutcome({
  children,
  onRetry,
  retrying = false,
  leaveLabel = 'Tutup',
  onLeave,
}: {
  children: ReactNode
  onRetry?: () => void
  retrying?: boolean
  leaveLabel?: string
  onLeave: () => void
}) {
  return (
    <YStack gap="$3">
      <ErrorBanner>{children}</ErrorBanner>
      <XStack gap="$2">
        <SecondaryButton flex={1} onPress={onLeave}>
          <ButtonLabel color="$terjagaTua">{leaveLabel}</ButtonLabel>
        </SecondaryButton>
        {onRetry ? (
          <PrimaryButton flex={1} disabled={retrying} opacity={retrying ? 0.5 : 1} onPress={onRetry}>
            <ButtonLabel color="$putih">{retrying ? 'Mengirim...' : 'Coba lagi'}</ButtonLabel>
          </PrimaryButton>
        ) : null}
      </XStack>
    </YStack>
  )
}
