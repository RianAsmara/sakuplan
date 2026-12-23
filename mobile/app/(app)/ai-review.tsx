import { useState } from 'react'
import { SafeAreaView } from 'react-native-safe-area-context'
import { ScrollView, Spinner, XStack, YStack } from 'tamagui'
import type { components } from '../../src/api/client'
import type { ApiError } from '../../src/api/errors'
import { DetailHeader } from '../../src/components/AppHeader'
import { DashedBox } from '../../src/components/DashedBox'
import { ErrorBanner } from '../../src/components/ErrorBanner'
import { PocketCard } from '../../src/components/PocketCard'
import {
  Amount,
  Body,
  BodyS,
  ButtonLabel,
  Meta,
  MetaS,
  PrimaryButton,
  Screen,
  SecondaryButton,
} from '../../src/components/primitives'
import { formatRupiah } from '../../src/format/money'
import { suggestionErrorMessage, suggestionKindLabel } from '../../src/suggestions/suggestionDisplay'
import { useApplySuggestion } from '../../src/suggestions/useApplySuggestion'
import { useBudgetSuggestions } from '../../src/suggestions/useBudgetSuggestions'
import { useDismissSuggestion } from '../../src/suggestions/useDismissSuggestion'

type BudgetSuggestion = components['schemas']['BudgetSuggestion']

function AmountRow({ label, amount, color }: { label: string; amount: number; color: string }) {
  return (
    <XStack
      justifyContent="space-between"
      alignItems="center"
      paddingVertical={7}
      borderTopWidth={1}
      borderTopColor="$leluasaRule"
    >
      <Meta>{label}</Meta>
      <Amount size={14} color={color}>
        {formatRupiah(amount)}
      </Amount>
    </XStack>
  )
}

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
    <DashedBox color="#D2A21B" fill="rgba(210,162,27,0.05)" radius={8} style={{ padding: 16 }}>
      <MetaS color="$leluasa" letterSpacing={0.44} marginBottom="$2">
        {`USULAN · ${suggestionKindLabel(suggestion.kind)}`}
      </MetaS>
      <Body marginBottom="$2">{suggestion.category_name}</Body>
      <AmountRow label="Saat ini" amount={suggestion.current_amount} color="$tinta" />
      <AmountRow label="Usulan" amount={suggestion.suggested_amount} color="$leluasa" />
      <Meta marginTop="$0.75" marginBottom="$3">
        {suggestion.explanation}
      </Meta>
      <XStack gap="$2" opacity={disabled ? 0.5 : 1}>
        <SecondaryButton
          flex={1}
          borderRadius={6}
          paddingVertical={10}
          hitSlop={{ top: 4, bottom: 4 }}
          disabled={disabled}
          accessibilityLabel={`Tolak usulan ${suggestion.category_name}`}
          onPress={onDismiss}
        >
          <ButtonLabel compact color="$tinta">
            Tolak
          </ButtonLabel>
        </SecondaryButton>
        <PrimaryButton
          flex={1}
          borderRadius={6}
          paddingVertical={10}
          hitSlop={{ top: 4, bottom: 4 }}
          disabled={disabled}
          accessibilityLabel={`Terapkan usulan ${suggestion.category_name}`}
          onPress={onApply}
        >
          <ButtonLabel compact color="$putih">
            Terapkan
          </ButtonLabel>
        </PrimaryButton>
      </XStack>
    </DashedBox>
  )
}

export default function AiReviewScreen() {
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
    <SafeAreaView style={{ flex: 1, backgroundColor: '#F7F8F4' }} edges={['top']}>
      <DetailHeader title="Rekomendasi AI" />
      <ScrollView flex={1} backgroundColor="$kertas">
        <Screen gap="$3">
          <Meta>Ini rekomendasi, bukan angka final. Kamu yang memutuskan.</Meta>

          {errorMessage ? <ErrorBanner>{errorMessage}</ErrorBanner> : null}

          {suggestions.isLoading ? (
            <YStack alignItems="center" paddingTop="$6">
              <Spinner size="large" color="$terjaga" />
            </YStack>
          ) : suggestions.isError ? (
            <Meta color="$peringatan">Gagal memuat rekomendasi. Coba lagi nanti.</Meta>
          ) : suggestions.data && suggestions.data.length > 0 ? (
            suggestions.data.map((suggestion) => (
              <SuggestionCard
                key={suggestion.id}
                suggestion={suggestion}
                disabled={busy}
                onDismiss={() => handle('dismiss', suggestion.id)}
                onApply={() => handle('apply', suggestion.id)}
              />
            ))
          ) : (
            <PocketCard padding="$5">
              <BodyS color="$kulit" textAlign="center">
                Tidak ada rekomendasi baru saat ini.
              </BodyS>
            </PocketCard>
          )}
        </Screen>
      </ScrollView>
    </SafeAreaView>
  )
}
