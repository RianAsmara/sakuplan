import { useState } from 'react'
import { YStack } from 'tamagui'
import { AddAccountCard } from '../../src/accounts/AddAccountCard'
import { accountTypeLabel } from '../../src/accounts/accountTypeLabels'
import { DeleteAccount } from '../../src/accounts/DeleteAccount'
import { DeletedAccounts } from '../../src/accounts/DeletedAccounts'
import { EditAccount } from '../../src/accounts/EditAccount'
import { useAccountBalances } from '../../src/accounts/useAccountBalances'
import { useAccounts } from '../../src/accounts/useAccounts'
import { AppScreen } from '../../src/components/AppScreen'
import { Amount, Body, ButtonLabel, LedgerRow, Meta, SecondaryButton } from '../../src/components/primitives'
import { EmptyState, ErrorState, SkeletonRows } from '../../src/components/states'
import { formatRupiah } from '../../src/format/money'

export default function AccountsScreen() {
  const [adding, setAdding] = useState(false)
  const [openId, setOpenId] = useState<string>()
  const accounts = useAccounts()
  const list = accounts.data ?? []
  const balances = useAccountBalances(list.map((account) => account.id))
  // A balance that did not load is not zero, so neither is the total.
  const complete = list.every((account) => balances.balancesById.has(account.id))
  const total = [...balances.balancesById.values()].reduce((sum, value) => sum + value, 0)

  if (adding) {
    return (
      <AppScreen title="Akun & saldo">
        <AddAccountCard onClose={() => setAdding(false)} />
      </AppScreen>
    )
  }

  // Gone from the list once it is deleted, which leads back to the list.
  const open = list.find((account) => account.id === openId)
  const openBalance = open && balances.balancesById.get(open.id)
  if (open && openBalance !== undefined) {
    const close = () => setOpenId(undefined)
    return (
      <AppScreen title={open.name} gap="$6">
        <EditAccount key={open.id} account={open} balance={openBalance} onClose={close} />
        <DeleteAccount
          account={open}
          balance={openBalance}
          others={list.filter((account) => account.id !== open.id)}
          onDeleted={close}
        />
      </AppScreen>
    )
  }

  return (
    <AppScreen title="Akun & saldo" gap="$5">
      {accounts.isLoading || (balances.isLoading && !complete) ? (
        <SkeletonRows />
      ) : !accounts.data || !complete ? (
        <ErrorState
          what="akun"
          onRetry={() => {
            void accounts.refetch()
            balances.refetch()
          }}
        />
      ) : list.length === 0 ? (
        <EmptyState
          title="Belum ada akun"
          body="Tambahkan dompet, rekening, atau e-wallet untuk mulai mencatat."
          action="Tambah akun"
          onAction={() => setAdding(true)}
        />
      ) : (
        <>
          <YStack>
            <Meta>Total saldo semua akun</Meta>
            <Amount size="xl">{formatRupiah(total)}</Amount>
            <Meta>Ketuk akun untuk mengubah atau menghapusnya.</Meta>
          </YStack>
          <YStack>
            {list.map((account) => (
              <LedgerRow
                key={account.id}
                pv={14}
                gap="$3"
                pressStyle={{ opacity: 0.6 }}
                onPress={() => setOpenId(account.id)}
                accessibilityRole="button"
                accessibilityHint="Ubah atau hapus akun"
              >
                <YStack flex={1}>
                  <Body>{account.name}</Body>
                  <Meta>
                    {account.spendable
                      ? accountTypeLabel(account.type)
                      : `${accountTypeLabel(account.type)}, tidak dihitung aman belanja`}
                  </Meta>
                </YStack>
                <Amount>{formatRupiah(balances.balancesById.get(account.id) ?? 0)}</Amount>
              </LedgerRow>
            ))}
          </YStack>
          <SecondaryButton onPress={() => setAdding(true)}>
            <ButtonLabel color="$terjagaTua">Tambah akun</ButtonLabel>
          </SecondaryButton>
        </>
      )}
      <DeletedAccounts />
    </AppScreen>
  )
}
