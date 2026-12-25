import { YStack } from 'tamagui'
import { ErrorBanner } from '../components/ErrorBanner'
import { Body, ButtonLabel, LedgerRow, Meta, SecondaryButton, SectionHeading } from '../components/primitives'
import { useAllAccounts } from './useAccounts'
import { useRestoreAccount } from './useChangeAccount'

export function DeletedAccounts() {
  const deleted = (useAllAccounts().data ?? []).filter((account) => account.archived_at)
  const restore = useRestoreAccount()
  if (deleted.length === 0) return null
  return (
    <YStack>
      <SectionHeading>Akun yang dihapus</SectionHeading>
      <Meta>Saldo yang masih ada di dalamnya ikut dihitung lagi setelah dikembalikan.</Meta>
      {deleted.map((account) => (
        <LedgerRow key={account.id} pv={14} gap="$3">
          <Body flex={1}>{account.name}</Body>
          <SecondaryButton
            disabled={restore.isPending}
            opacity={restore.isPending ? 0.5 : 1}
            accessibilityLabel={`Kembalikan ${account.name}`}
            onPress={() => restore.mutate(account.id)}
          >
            <ButtonLabel color="$terjagaTua">Kembalikan</ButtonLabel>
          </SecondaryButton>
        </LedgerRow>
      ))}
      {restore.isError ? (
        <ErrorBanner>Akun belum dikembalikan. Periksa koneksimu, lalu coba lagi.</ErrorBanner>
      ) : null}
    </YStack>
  )
}
