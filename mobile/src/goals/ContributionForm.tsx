import { useState } from 'react'
import { XStack, YStack } from 'tamagui'
import { useAccounts } from '../accounts/useAccounts'
import { OUTCOME_UNKNOWN } from '../api/errors'
import { Choices } from '../components/Choices'
import { ErrorBanner } from '../components/ErrorBanner'
import { Body, ButtonLabel, Meta, PrimaryButton, SecondaryButton } from '../components/primitives'
import { RupiahInput } from '../components/RupiahInput'
import { ErrorState } from '../components/states'
import { UnclearOutcome } from '../components/UnclearOutcome'
import { formatRupiah } from '../format/money'
import { useContributeToGoal } from './useContributeToGoal'

/** Mounted only while open: each opening is a new request. */
export function ContributionForm({ goalId, onClose }: { goalId: string; onClose: () => void }) {
  const [amount, setAmount] = useState(0)
  const [accountId, setAccountId] = useState<string>()
  const accounts = useAccounts()
  const contribute = useContributeToGoal()
  const account = accounts.data?.find((option) => option.id === accountId)
  const canSave = amount > 0 && !!accountId && !contribute.isPending

  if (contribute.unclear) {
    return (
      <YStack gap="$3">
        <Body fontWeight="600">{`Tambah dana ${formatRupiah(contribute.unclear.amount)}`}</Body>
        <UnclearOutcome
          onRetry={() => contribute.retry({ onSuccess: onClose })}
          retrying={contribute.isPending}
          onLeave={onClose}
        >
          {OUTCOME_UNKNOWN}
        </UnclearOutcome>
      </YStack>
    )
  }

  return (
    <YStack gap="$3">
      <RupiahInput
        value={amount}
        onChangeValue={setAmount}
        accessibilityLabel="Jumlah dana"
        placeholder="Jumlah (Rp)"
      />
      {accounts.isError && !accounts.data ? (
        <ErrorState what="akun" onRetry={() => void accounts.refetch()} retrying={accounts.isFetching} />
      ) : (
        <Choices
          id={`contribution-account-${goalId}`}
          label="Dari akun"
          options={(accounts.data ?? []).map((account) => ({ value: account.id, label: account.name }))}
          value={accountId}
          onChange={setAccountId}
        />
      )}
      {account && !account.spendable ? (
        <Meta>
          Dana dari akun ini menambah target, tetapi tidak mengurangi komitmen yang masih disisihkan.
        </Meta>
      ) : null}
      {contribute.isError ? (
        <ErrorBanner>Dana belum ditambahkan. Periksa isiannya, lalu coba lagi.</ErrorBanner>
      ) : null}
      <XStack gap="$2">
        <SecondaryButton flex={1} onPress={onClose}>
          <ButtonLabel color="$terjagaTua">Batal</ButtonLabel>
        </SecondaryButton>
        <PrimaryButton
          flex={1}
          disabled={!canSave}
          opacity={canSave ? 1 : 0.5}
          onPress={() => {
            if (canSave) contribute.mutate({ goalId, accountId, amount }, { onSuccess: onClose })
          }}
        >
          <ButtonLabel color="$putih">{contribute.isPending ? 'Menyimpan...' : 'Simpan'}</ButtonLabel>
        </PrimaryButton>
      </XStack>
    </YStack>
  )
}
