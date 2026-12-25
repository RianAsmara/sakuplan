import { useState } from 'react'
import { XStack, YStack } from 'tamagui'
import { useAccounts } from '../accounts/useAccounts'
import type { components } from '../api/client'
import { OUTCOME_UNKNOWN } from '../api/errors'
import { useCategories } from '../categories/useCategories'
import { Choices } from '../components/Choices'
import { ErrorBanner } from '../components/ErrorBanner'
import {
  Body,
  ButtonLabel,
  FieldLabel,
  Meta,
  PrimaryButton,
  SecondaryButton,
  SegmentButton,
  SegmentLabel,
} from '../components/primitives'
import { RupiahInput } from '../components/RupiahInput'
import { ErrorState } from '../components/states'
import { TextField } from '../components/TextField'
import { UnclearOutcome } from '../components/UnclearOutcome'
import { daysAgo, toRFC3339 } from '../format/date'
import { formatRupiah } from '../format/money'
import { adjustmentReason, type AdjustmentDirection } from './adjustmentReason'
import { useCreateTransaction } from './useCreateTransaction'

type TransactionType = components['schemas']['CreateTransactionType']

const TYPE_LABELS: Record<TransactionType, string> = {
  expense: 'Pengeluaran',
  income: 'Pemasukan',
  transfer: 'Transfer',
  adjustment: 'Penyesuaian',
}

export function TransactionForm({
  initialType = 'expense',
  onClose,
}: {
  initialType?: TransactionType
  onClose: () => void
}) {
  const accounts = useAccounts()
  const [type, setType] = useState<TransactionType>(initialType)
  const [chosenAccount, setAccountId] = useState<string>()
  const [chosenDestination, setDestinationId] = useState<string>()
  const [chosenCategory, setCategoryId] = useState<string>()
  const [amount, setAmount] = useState(0)
  const [note, setNote] = useState('')
  const [reason, setReason] = useState('')
  const [direction, setDirection] = useState<AdjustmentDirection>('increase')
  const [day, setDay] = useState<'today' | 'yesterday'>('today')
  const createTransaction = useCreateTransaction()

  const usesCategory = type === 'income' || type === 'expense'
  const categories = useCategories(usesCategory ? type : undefined)
  const categoryList = usesCategory ? (categories.data ?? []) : []
  // A single option is chosen for the user.
  const categoryId = categoryList.length === 1 ? categoryList[0].id : chosenCategory

  const allAccounts = accounts.data ?? []
  // Expenses come from a spending account; money can be received, moved or corrected in any.
  const options = type === 'expense' ? allAccounts.filter((account) => account.spendable) : allAccounts
  const accountId =
    options.length === 1 ? options[0].id : options.find((account) => account.id === chosenAccount)?.id
  const destinations = allAccounts.filter((account) => account.id !== accountId)
  const destination =
    destinations.length === 1 && accountId
      ? destinations[0]
      : destinations.find((account) => account.id === chosenDestination)
  const types = (['expense', 'income', 'transfer', 'adjustment'] as const).filter(
    (option) => option !== 'transfer' || allAccounts.length >= 2,
  )

  const complete =
    !!accountId &&
    amount > 0 &&
    (!usesCategory || !!categoryId) &&
    (type !== 'transfer' || !!destination) &&
    (type !== 'adjustment' || adjustmentReason('increase', reason).length > 0)
  const canSubmit = complete && !createTransaction.isPending

  function handleSubmit() {
    if (!canSubmit || !accountId) return
    createTransaction.mutate(
      {
        type,
        account_id: accountId,
        destination_account_id: type === 'transfer' ? destination?.id : undefined,
        category_id: usesCategory ? categoryId : undefined,
        amount,
        occurred_at: toRFC3339(day === 'today' ? new Date() : daysAgo(new Date(), 1)),
        note: type === 'adjustment' ? undefined : note.trim() || undefined,
        reason: type === 'adjustment' ? adjustmentReason(direction, reason) : undefined,
      },
      { onSuccess: onClose },
    )
  }

  if (createTransaction.unclear) {
    const { type: sentType, amount: sentAmount } = createTransaction.unclear
    return (
      <YStack gap="$4">
        <Body fontWeight="600">{`${TYPE_LABELS[sentType]} ${formatRupiah(sentAmount)}`}</Body>
        <UnclearOutcome
          onRetry={() => createTransaction.retry({ onSuccess: onClose })}
          retrying={createTransaction.isPending}
          onLeave={onClose}
        >
          {OUTCOME_UNKNOWN}
        </UnclearOutcome>
      </YStack>
    )
  }

  return (
    <YStack gap="$5">
      <XStack gap="$2" flexWrap="wrap">
        {types.map((option) => (
          <SegmentButton
            key={option}
            selected={type === option}
            flexBasis="47%"
            accessibilityRole="radio"
            accessibilityState={{ checked: type === option }}
            onPress={() => {
              setType(option)
              setCategoryId(undefined)
            }}
          >
            <SegmentLabel selected={type === option}>{TYPE_LABELS[option]}</SegmentLabel>
          </SegmentButton>
        ))}
      </XStack>

      <YStack gap="$1">
        <FieldLabel htmlFor="tx-amount">Jumlah (Rp)</FieldLabel>
        <RupiahInput
          id="tx-amount"
          value={amount}
          onChangeValue={setAmount}
          fontSize={28}
          fontWeight="700"
        />
      </YStack>

      {type === 'adjustment' ? (
        <Choices
          id="tx-direction"
          label="Saldo"
          options={[
            { value: 'increase', label: 'Bertambah' },
            { value: 'decrease', label: 'Berkurang' },
          ]}
          value={direction}
          onChange={setDirection}
        />
      ) : null}

      <Choices
        id="tx-account"
        label={type === 'transfer' ? 'Dari akun' : 'Akun'}
        options={options.map((account) => ({ value: account.id, label: account.name }))}
        value={accountId}
        onChange={setAccountId}
      />
      {accounts.data && options.length === 0 ? (
        <Meta>
          Belum ada akun yang bisa dipakai belanja. Untuk memakai uang tabungan, transfer dulu ke akun
          belanja.
        </Meta>
      ) : null}

      {type === 'transfer' ? (
        <YStack gap="$2">
          <Choices
            id="tx-destination"
            label="Ke akun"
            options={destinations.map((account) => ({ value: account.id, label: account.name }))}
            value={destination?.id}
            onChange={setDestinationId}
          />
          {destination && !destination.spendable ? (
            <Meta>
              Uang di akun ini tidak dihitung aman belanja. Transfer tidak mengurangi sisa komitmen
              tabungan; untuk itu, pakai Tambah dana di Target tabungan.
            </Meta>
          ) : null}
        </YStack>
      ) : null}

      {usesCategory && categories.isError && !categories.data ? (
        <ErrorState what="kategori" onRetry={() => void categories.refetch()} />
      ) : categoryList.length > 1 ? (
        <Choices
          id="tx-category"
          label="Kategori"
          options={categoryList.map((category) => ({ value: category.id, label: category.name }))}
          value={categoryId}
          onChange={setCategoryId}
        />
      ) : null}

      <Choices
        id="tx-date"
        label="Tanggal"
        options={[
          { value: 'today', label: 'Hari ini' },
          { value: 'yesterday', label: 'Kemarin' },
        ]}
        value={day}
        onChange={setDay}
      />

      {type === 'adjustment' ? (
        <YStack gap="$1">
          <FieldLabel htmlFor="tx-reason">Alasan</FieldLabel>
          <TextField
            id="tx-reason"
            value={reason}
            onChangeText={setReason}
            placeholder="Contoh: Selisih uang tunai"
          />
        </YStack>
      ) : (
        <YStack gap="$1">
          <FieldLabel htmlFor="tx-note">Catatan (opsional)</FieldLabel>
          <TextField id="tx-note" value={note} onChangeText={setNote} />
        </YStack>
      )}

      {createTransaction.isError ? (
        <ErrorBanner>
          Transaksi belum tersimpan. Periksa isiannya, lalu coba lagi.
        </ErrorBanner>
      ) : null}
      <XStack gap="$2">
        <SecondaryButton flex={1} onPress={onClose}>
          <ButtonLabel color="$terjagaTua">Batal</ButtonLabel>
        </SecondaryButton>
        <PrimaryButton
          flex={1}
          opacity={canSubmit ? 1 : 0.5}
          disabled={!canSubmit}
          accessibilityState={{ disabled: !canSubmit }}
          onPress={handleSubmit}
        >
          <ButtonLabel color="$putih">
            {createTransaction.isPending ? 'Menyimpan...' : 'Simpan'}
          </ButtonLabel>
        </PrimaryButton>
      </XStack>
    </YStack>
  )
}
