import { useEffect, useState } from 'react'
import { AccessibilityInfo } from 'react-native'
import { View, XStack, YStack } from 'tamagui'
import { Body, ButtonLabel, Meta, PrimaryButton, SecondaryButton } from './primitives'

/** A query failed and there is nothing older to show. */
export function ErrorState({
  what,
  onRetry,
  retrying = false,
}: {
  /** What could not be loaded, for example "tagihan". */
  what: string
  onRetry: () => void
  retrying?: boolean
}) {
  return (
    <YStack gap="$3" paddingVertical="$2" accessibilityLiveRegion="polite">
      <Body>{`Gagal memuat ${what}. Periksa koneksimu, lalu coba lagi.`}</Body>
      <SecondaryButton
        alignSelf="flex-start"
        paddingHorizontal={20}
        disabled={retrying}
        opacity={retrying ? 0.5 : 1}
        onPress={onRetry}
      >
        <ButtonLabel color="$terjagaTua">{retrying ? 'Memuat...' : 'Coba lagi'}</ButtonLabel>
      </SecondaryButton>
    </YStack>
  )
}

/** Nothing here yet: says what belongs here and offers the next step. */
export function EmptyState({
  title,
  body,
  action,
  onAction,
}: {
  title: string
  body?: string
  action?: string
  onAction?: () => void
}) {
  return (
    <YStack gap="$3" paddingVertical="$2">
      <YStack gap="$1">
        <Body fontWeight="600">{title}</Body>
        {body ? <Meta>{body}</Meta> : null}
      </YStack>
      {action ? (
        <PrimaryButton onPress={onAction}>
          <ButtonLabel color="$putih">{action}</ButtonLabel>
        </PrimaryButton>
      ) : null}
    </YStack>
  )
}

function useReducedMotion(): boolean {
  const [reduced, setReduced] = useState(false)
  useEffect(() => {
    void AccessibilityInfo.isReduceMotionEnabled().then(setReduced)
    const subscription = AccessibilityInfo.addEventListener('reduceMotionChanged', setReduced)
    return () => subscription.remove()
  }, [])
  return reduced
}

/** Placeholder rows in the shape of the list that is loading. */
export function SkeletonRows({ rows = 4 }: { rows?: number }) {
  const reduced = useReducedMotion()
  const [dim, setDim] = useState(false)
  useEffect(() => {
    if (reduced) return
    const timer = setInterval(() => setDim((value) => !value), 700)
    return () => clearInterval(timer)
  }, [reduced])

  return (
    <YStack
      accessible
      accessibilityLabel="Memuat"
      accessibilityState={{ busy: true }}
      opacity={dim ? 0.55 : 1}
      transition="medium"
    >
      {Array.from({ length: rows }, (_, index) => (
        <XStack
          key={index}
          justifyContent="space-between"
          alignItems="center"
          paddingVertical={16}
          borderTopWidth={1}
          borderTopColor="$hairline"
        >
          <YStack gap={8}>
            <View width={index % 2 ? 110 : 140} height={14} borderRadius={4} backgroundColor="$tekan" />
            <View width={80} height={11} borderRadius={4} backgroundColor="$tekan" />
          </YStack>
          <View width={84} height={14} borderRadius={4} backgroundColor="$tekan" />
        </XStack>
      ))}
    </YStack>
  )
}
