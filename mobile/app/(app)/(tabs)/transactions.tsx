import { useMemo, useState } from 'react'
import { useLocalSearchParams, useRouter } from 'expo-router'
import { Plus } from '@tamagui/lucide-icons-2'
import { YStack } from 'tamagui'
import { AddAccountCard } from '../../../src/accounts/AddAccountCard'
import { useAccounts, useAllAccounts } from '../../../src/accounts/useAccounts'
import { useCategories } from '../../../src/categories/useCategories'
import { TabHeader } from '../../../src/components/AppHeader'
import { AppScreen } from '../../../src/components/AppScreen'
import { ButtonLabel, PrimaryButton, SecondaryButton } from '../../../src/components/primitives'
import { EmptyState, ErrorState, SkeletonRows } from '../../../src/components/states'
import { TransactionForm } from '../../../src/transactions/TransactionForm'
import { TransactionListItem } from '../../../src/transactions/TransactionListItem'
import { useInfiniteTransactions } from '../../../src/transactions/useInfiniteTransactions'

export default function TransactionsScreen() {
  const router = useRouter()
  // Other screens open the income form with ?catat=income. A form that is open already stays.
  const { catat } = useLocalSearchParams<{ catat?: string }>()
  const [opened, setAdding] = useState<'expense' | 'income' | null>(null)
  const adding = opened ?? (catat === 'income' ? 'income' : null)
  const accounts = useAccounts()
  const hasAccounts = (accounts.data?.length ?? 0) > 0
  // The history outlives the accounts it was written from.
  const hadAccounts = (useAllAccounts().data?.length ?? 0) > 0

  function closeForm() {
    setAdding(null)
    if (catat) router.setParams({ catat: undefined })
  }

  if (adding && hasAccounts) {
    return (
      <AppScreen gap="$5">
        <TabHeader title="Catat transaksi" />
        <TransactionForm initialType={adding} onClose={closeForm} />
      </AppScreen>
    )
  }

  return (
    <AppScreen gap="$4">
      <TabHeader
        title="Transaksi"
        action={
          hasAccounts ? (
            <PrimaryButton onPress={() => setAdding('expense')} accessibilityLabel="Catat transaksi">
              <Plus size={20} color="$putih" />
              <ButtonLabel color="$putih">Catat</ButtonLabel>
            </PrimaryButton>
          ) : undefined
        }
      />
      {hasAccounts || hadAccounts ? (
        <History onAdd={() => (hasAccounts ? setAdding('expense') : router.push('/(app)/accounts'))} />
      ) : accounts.isError ? (
        <ErrorState
          what="akun"
          onRetry={() => void accounts.refetch()}
          retrying={accounts.isFetching}
        />
      ) : accounts.isLoading ? (
        <SkeletonRows />
      ) : (
        <AddAccountCard />
      )}
    </AppScreen>
  )
}

function History({ onAdd }: { onAdd: () => void }) {
  const accounts = useAllAccounts()
  const categories = useCategories()
  const transactions = useInfiniteTransactions()
  const items = transactions.data?.pages.flatMap((page) => page.data) ?? []
  const categoriesById = useMemo(
    () => new Map((categories.data ?? []).map((category) => [category.id, category])),
    [categories.data],
  )
  const accountsById = useMemo(
    () => new Map((accounts.data ?? []).map((account) => [account.id, account])),
    [accounts.data],
  )

  if (transactions.isLoading) return <SkeletonRows rows={6} />
  if (!transactions.data) {
    return (
      <ErrorState
        what="riwayat transaksi"
        onRetry={() => void transactions.refetch()}
        retrying={transactions.isFetching}
      />
    )
  }
  if (items.length === 0) {
    return (
      <EmptyState
        title="Belum ada transaksi"
        body="Catat pengeluaran atau pemasukan pertamamu supaya angka aman belanja ikut bergerak."
        action="Catat transaksi"
        onAction={onAdd}
      />
    )
  }
  return (
    <YStack>
      {items.map((item) => (
        <TransactionListItem
          key={item.id}
          transaction={item}
          categoriesById={categoriesById}
          accountsById={accountsById}
        />
      ))}
      {transactions.hasNextPage ? (
        <SecondaryButton
          marginTop="$3"
          disabled={transactions.isFetchingNextPage}
          opacity={transactions.isFetchingNextPage ? 0.5 : 1}
          onPress={() => void transactions.fetchNextPage()}
        >
          <ButtonLabel color="$terjagaTua">
            {transactions.isFetchingNextPage ? 'Memuat...' : 'Muat lebih banyak'}
          </ButtonLabel>
        </SecondaryButton>
      ) : null}
    </YStack>
  )
}
