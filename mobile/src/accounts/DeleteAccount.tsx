import { useState } from 'react'
import { XStack, YStack } from 'tamagui'
import { useBills } from '../bills/useBills'
import { Choices } from '../components/Choices'
import { ErrorBanner } from '../components/ErrorBanner'
import { Body, ButtonLabel, InlineAction, Meta, PrimaryButton, SecondaryButton, SectionHeading } from '../components/primitives'
import { ErrorState, SkeletonRows } from '../components/states'
import { formatRupiah } from '../format/money'
import { deletionEffect } from './deletionEffect'
import { useDeleteAccount } from './useChangeAccount'
import type { components } from '../api/client'

type Account = components['schemas']['Account']
const LEAVE = 'leave'

/** Asks where the money and the bills go before the account is taken out of use. */
export function DeleteAccount({
  account,
  balance,
  others,
  onDeleted,
}: {
  account: Account
  balance: number
  others: Account[]
  onDeleted: () => void
}) {
  const [asking, setAsking] = useState(false)
  const [money, setMoney] = useState<string>()
  const [payer, setPayer] = useState<string>()
  const bills = useBills()
  const remove = useDeleteAccount(account.id)

  if (!asking) {
    return (
      <XStack
        alignSelf="flex-start"
        minHeight={48}
        alignItems="center"
        onPress={() => setAsking(true)}
        accessibilityRole="button"
        accessibilityLabel={`Hapus akun ${account.name}`}
      >
        <InlineAction color="$peringatan">Hapus akun</InlineAction>
      </XStack>
    )
  }
  if (!bills.data) {
    return bills.isError ? (
      <ErrorState what="tagihan" onRetry={() => void bills.refetch()} retrying={bills.isFetching} />
    ) : (
      <SkeletonRows />
    )
  }

  const paidFromHere = bills.data.filter((bill) => bill.active && bill.account_id === account.id)
  const stuck = paidFromHere.length > 0 && others.length === 0
  const destination = others.find((other) => other.id === money)
  const newPayer = others.find((other) => other.id === payer)
  const decided =
    (balance <= 0 || money === LEAVE || !!destination) && (paidFromHere.length === 0 || !!newPayer)
  const canDelete = decided && !remove.isPending

  return (
    <YStack gap="$4">
      <SectionHeading>{`Hapus ${account.name}?`}</SectionHeading>
      <Body>
        Akun ini hilang dari daftar dan pilihan. Riwayat transaksinya tetap ada, dan akunnya bisa
        dikembalikan dari halaman Akun & saldo.
      </Body>

      {balance > 0 ? (
        <YStack gap="$2">
          <Choices
            id="delete-money"
            label={`Sisa saldo ${formatRupiah(balance)}`}
            options={[
              ...others.map((other) => ({ value: other.id, label: `Pindahkan ke ${other.name}` })),
              { value: LEAVE, label: 'Tidak dipindahkan' },
            ]}
            value={money}
            onChange={setMoney}
          />
          {destination || money === LEAVE ? (
            <Meta>{deletionEffect(balance, account.spendable, destination)}</Meta>
          ) : null}
        </YStack>
      ) : balance < 0 ? (
        <Body>
          {`Saldonya minus ${formatRupiah(-balance)} dan tidak lagi dihitung setelah dihapus. ${deletionEffect(balance, account.spendable)} Kalau kekurangan itu masih harus kamu bayar, catat dulu.`}
        </Body>
      ) : null}

      {stuck ? (
        <Body>
          {`${paidFromHere.map((bill) => bill.name).join(', ')} dibayar dari akun ini. Tambahkan akun lain dulu, atau hentikan tagihannya.`}
        </Body>
      ) : paidFromHere.length > 0 ? (
        <Choices
          id="delete-bills"
          label={`${paidFromHere.map((bill) => bill.name).join(', ')} selanjutnya dibayar dari`}
          options={others.map((other) => ({ value: other.id, label: other.name }))}
          value={payer}
          onChange={setPayer}
        />
      ) : null}

      {remove.error ? (
        <ErrorBanner>
          {remove.error.outcomeUnknown
            ? 'Belum ada jawaban dari server. Coba lagi, uangnya tidak akan dipindahkan dua kali.'
            : remove.error.status === 409
              ? 'Akun ini belum dihapus karena saldo atau tagihannya baru berubah. Periksa lagi, lalu coba lagi.'
              : 'Akun ini belum dihapus. Muat ulang halaman ini, lalu coba lagi.'}
        </ErrorBanner>
      ) : null}
      <XStack gap="$2">
        <SecondaryButton
          flex={1}
          onPress={() => {
            setAsking(false)
            setMoney(undefined)
            setPayer(undefined)
            remove.reset()
          }}
        >
          <ButtonLabel color="$terjagaTua">Batal</ButtonLabel>
        </SecondaryButton>
        <PrimaryButton
          flex={1}
          backgroundColor="$peringatan"
          disabled={!canDelete}
          opacity={canDelete ? 1 : 0.5}
          accessibilityState={{ disabled: !canDelete }}
          onPress={() => {
            if (!canDelete) return
            remove.mutate(
              {
                expected_balance: balance,
                ...(balance > 0 && destination ? { move_balance_to_account_id: destination.id } : {}),
                ...(paidFromHere.length > 0 && newPayer ? { move_bills_to_account_id: newPayer.id } : {}),
              },
              { onSuccess: onDeleted },
            )
          }}
        >
          <ButtonLabel color="$putih">{remove.isPending ? 'Menghapus...' : 'Hapus akun'}</ButtonLabel>
        </PrimaryButton>
      </XStack>
    </YStack>
  )
}
