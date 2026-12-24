import { useState } from 'react'
import { XStack, YStack } from 'tamagui'
import type { ApiError } from '../api/errors'
import { ErrorBanner } from './ErrorBanner'
import { Body, ButtonLabel, InlineAction, PrimaryButton, SecondaryButton } from './primitives'

/** A text action that first says what will happen, and asks. Repeating `onConfirm` must be harmless. */
export function ConfirmAction({
  label,
  accessibilityLabel,
  consequence,
  pending,
  error,
  onConfirm,
  onCancel,
}: {
  label: string
  accessibilityLabel: string
  consequence: string
  pending: boolean
  error: ApiError | null
  onConfirm: () => void
  onCancel: () => void
}) {
  const [asking, setAsking] = useState(false)
  if (!asking) {
    return (
      <XStack
        alignSelf="flex-start"
        minHeight={48}
        alignItems="center"
        onPress={() => setAsking(true)}
        accessibilityRole="button"
        accessibilityLabel={accessibilityLabel}
      >
        <InlineAction color="$peringatan">{label}</InlineAction>
      </XStack>
    )
  }
  return (
    <YStack gap="$3" paddingTop="$2">
      <Body>{consequence}</Body>
      {error ? (
        <ErrorBanner>
          {error.outcomeUnknown
            ? 'Belum ada jawaban dari server. Coba lagi.'
            : 'Belum berhasil. Muat ulang halaman ini, lalu coba lagi.'}
        </ErrorBanner>
      ) : null}
      <XStack gap="$2">
        <SecondaryButton
          flex={1}
          onPress={() => {
            setAsking(false)
            onCancel()
          }}
        >
          <ButtonLabel color="$terjagaTua">Batal</ButtonLabel>
        </SecondaryButton>
        <PrimaryButton
          flex={1}
          backgroundColor="$peringatan"
          disabled={pending}
          opacity={pending ? 0.5 : 1}
          onPress={onConfirm}
        >
          <ButtonLabel color="$putih">{pending ? 'Memproses...' : label}</ButtonLabel>
        </PrimaryButton>
      </XStack>
    </YStack>
  )
}
