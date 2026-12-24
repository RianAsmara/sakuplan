import { useState } from 'react'
import { useRouter } from 'expo-router'
import { XStack, YStack } from 'tamagui'
import type { components } from '../../src/api/client'
import type { ApiError } from '../../src/api/errors'
import { useCurrentUser } from '../../src/auth/useCurrentUser'
import { AppScreen } from '../../src/components/AppScreen'
import { ErrorBanner } from '../../src/components/ErrorBanner'
import {
  Amount,
  Body,
  BodyS,
  ButtonLabel,
  Meta,
  PrimaryButton,
  SecondaryButton,
} from '../../src/components/primitives'
import { EmptyState, ErrorState, SkeletonRows } from '../../src/components/states'
import { formatRupiah } from '../../src/format/money'
import { suggestionErrorMessage, suggestionKindLabel } from '../../src/suggestions/suggestionDisplay'
import { useApplySuggestion } from '../../src/suggestions/useApplySuggestion'
import { useBudgetSuggestions } from '../../src/suggestions/useBudgetSuggestions'
import { useDismissSuggestion } from '../../src/suggestions/useDismissSuggestion'

type BudgetSuggestion = components['schemas']['BudgetSuggestion']

function SuggestionCard({
  suggestion,
  disabled,
  onDismiss,
  onApply,
}: {
  suggestion: BudgetSuggestion
  disabled: boolean
  onDismiss: () => void
  onApply: () => void
}) {
  return (
    <YStack gap="$3" paddingVertical={18} borderTopWidth={1} borderTopColor="$hairline">
      <YStack gap={2}>
        <Body fontWeight="600">{suggestion.category_name}</Body>
        <Meta color="$leluasaTeks">{suggestionKindLabel(suggestion.kind)}</Meta>
      </YStack>
      <XStack gap="$5">
        <YStack flex={1}>
          <Meta>Sekarang</Meta>
          <Amount>{formatRupiah(suggestion.current_amount)}</Amount>
        </YStack>
        <YStack flex={1}>
          <Meta>Usulan</Meta>
          <Amount>{formatRupiah(suggestion.suggested_amount)}</Amount>
        </YStack>
      </XStack>
      <BodyS>{suggestion.explanation}</BodyS>
      <XStack gap="$2" opacity={disabled ? 0.5 : 1}>
        <SecondaryButton
          flex={1}
          disabled={disabled}
          accessibilityLabel={`Tolak usulan ${suggestion.category_name}`}
          onPress={onDismiss}
        >
          <ButtonLabel color="$terjagaTua">Tolak</ButtonLabel>
        </SecondaryButton>
        <PrimaryButton
          flex={1}
          disabled={disabled}
          accessibilityLabel={`Terapkan usulan ${suggestion.category_name}`}
          onPress={onApply}
        >
          <ButtonLabel color="$putih">Terapkan</ButtonLabel>
        </PrimaryButton>
      </XStack>
    </YStack>
  )
}

export default function AiReviewScreen() {
  const router = useRouter()
  const { data: user } = useCurrentUser()
  const suggestions = useBudgetSuggestions()
  const apply = useApplySuggestion()
  const dismiss = useDismissSuggestion()
  // Held here, not in the card: the refetch after a conflict removes the card
  // the message is about.
  const [errorMessage, setErrorMessage] = useState<string | null>(null)
  const busy = apply.isPending || dismiss.isPending

  function handle(action: 'apply' | 'dismiss', id: string) {
    setErrorMessage(null)
    const mutation = action === 'apply' ? apply : dismiss
    mutation.mutate(id, {
      onError: (error: ApiError) => setErrorMessage(suggestionErrorMessage(action, error.status)),
    })
  }

  return (
    <AppScreen title="Usulan anggaran" gap="$4" paddingTop={8}>
      <Meta>
        Angkanya dihitung dengan aturan tetap dari catatanmu. AI paling jauh hanya menyusun kalimat
        penjelasannya. Anggaran hanya berubah kalau kamu menerapkan usulannya.
      </Meta>
      {errorMessage ? <ErrorBanner>{errorMessage}</ErrorBanner> : null}
      {suggestions.isLoading ? (
        <SkeletonRows rows={3} />
      ) : suggestions.isError && !suggestions.data ? (
        <ErrorState
          what="rekomendasi"
          onRetry={() => void suggestions.refetch()}
          retrying={suggestions.isFetching}
        />
      ) : suggestions.data && suggestions.data.length > 0 ? (
        <YStack>
          {suggestions.data.map((suggestion) => (
            <SuggestionCard
              key={suggestion.id}
              suggestion={suggestion}
              disabled={busy}
              onDismiss={() => handle('dismiss', suggestion.id)}
              onApply={() => handle('apply', suggestion.id)}
            />
          ))}
        </YStack>
      ) : user && !user.ai_consent ? (
        <EmptyState
          title="Rekomendasi AI belum diizinkan"
          body="Aktifkan izinnya di profil kalau kamu mau usulan penyesuaian anggaran."
          action="Buka profil"
          onAction={() => router.push('/(app)/profile')}
        />
      ) : (
        <EmptyState
          title="Tidak ada usulan baru"
          body="Usulan muncul di sini kalau ada yang bisa disesuaikan di anggaranmu."
        />
      )}
    </AppScreen>
  )
}
