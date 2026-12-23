import { useState } from 'react'
import { XStack, YStack } from 'tamagui'
import { useAccounts } from '../accounts/useAccounts'
import type { components } from '../api/client'
import { moneyErrorMessage } from '../api/errors'
import { useCategories } from '../categories/useCategories'
import { ErrorBanner } from '../components/ErrorBanner'
import {
  ButtonLabel,
  Chip,
  ChipLabel,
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
import { daysAgo, toRFC3339 } from '../format/date'
import { adjustmentReason, type AdjustmentDirection } from './adjustmentReason'
import { useCreateTransaction } from './useCreateTransaction'

type TransactionType = components['schemas']['CreateTransactionType']

const TYPE_LABELS: Record<TransactionType, string> = {
  expense: 'Pengeluaran',
  income: 'Pemasukan',
  transfer: 'Transfer',
  adjustment: 'Penyesuaian',
}

function Choices<T extends string>({
  label,
  id,
  options,
  value,
  onChange,
}: {
  label: string
  id: string
  options: { value: T; label: string }[]
  value: T | undefined
  onChange: (value: T) => void
}) {
  return (
    <YStack gap="$2">
      <FieldLabel htmlFor={id}>{label}</FieldLabel>
      <XStack gap="$2" flexWrap="wrap">
        {options.map((option) => (
          <Chip
            key={option.value}
            selected={value === option.value}
            hitSlop={4}
            accessibilityRole="radio"
            accessibilityState={{ checked: value === option.value }}
            onPress={() => onChange(option.value)}
          >
            <ChipLabel selected={value === option.value}>{option.label}</ChipLabel>
          </Chip>
        ))}
      </XStack>
    </YStack>
  )
}

export function TransactionForm({ onClose }: { onClose: () => void }) {
  const accounts = useAccounts()
  const [type, setType] = useState<TransactionType>('expense')
  const [chosenAccount, setAccountId] = useState<string>()
  const [destinationId, setDestinationId] = useState<string>()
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

  const spendable = accounts.data?.filter((account) => account.spendable) ?? []
  const accountId = spendable.length === 1 ? spendable[0].id : chosenAccount
  const types = (['expense', 'income', 'transfer', 'adjustment'] as const).filter(
    (option) => option !== 'transfer' || spendable.length >= 2,
  )

  const complete =
    !!accountId &&
    amount > 0 &&
    (!usesCategory || !!categoryId) &&
    (type !== 'transfer' || (!!destinationId && destinationId !== accountId)) &&
    (type !== 'adjustment' || adjustmentReason('increase', reason).length > 0)
  const canSubmit = complete && !createTransaction.isPending

  function handleSubmit() {
    if (!canSubmit || !accountId) return
    createTransaction.mutate(
      {
        type,
        account_id: accountId,
        destination_account_id: type === 'transfer' ? destinationId : undefined,
        category_id: usesCategory ? categoryId : undefined,
        amount,
        occurred_at: toRFC3339(day === 'today' ? new Date() : daysAgo(new Date(), 1)),
        note: type === 'adjustment' ? undefined : note.trim() || undefined,
        reason: type === 'adjustment' ? adjustmentReason(direction, reason) : undefined,
      },
      { onSuccess: onClose },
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
        options={spendable.map((account) => ({ value: account.id, label: account.name }))}
        value={accountId}
        onChange={setAccountId}
      />
      {spendable.length === 0 ? (
        <Meta>Belum ada akun yang bisa dipakai belanja. Akun tabungan tidak bisa dipilih di sini.</Meta>
      ) : null}

      {type === 'transfer' ? (
        <Choices
          id="tx-destination"
          label="Ke akun"
          options={spendable
            .filter((account) => account.id !== accountId)
            .map((account) => ({ value: account.id, label: account.name }))}
          value={destinationId}
          onChange={setDestinationId}
        />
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
          {moneyErrorMessage(
            createTransaction.error,
            'Transaksi belum tersimpan. Periksa isiannya, lalu coba lagi.',
          )}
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
