import { useState } from 'react'
import { useRouter } from 'expo-router'
import { XStack, YStack } from 'tamagui'
import { useAccounts } from '../accounts/useAccounts'
import { useCategories } from '../categories/useCategories'
import { Choices } from '../components/Choices'
import { ErrorBanner } from '../components/ErrorBanner'
import {
  ButtonLabel,
  FieldLabel,
  Meta,
  PrimaryButton,
  SecondaryButton,
  SectionHeading,
} from '../components/primitives'
import { RupiahInput } from '../components/RupiahInput'
import { EmptyState, ErrorState, SkeletonRows } from '../components/states'
import { TextField } from '../components/TextField'
import { UnclearOutcome } from '../components/UnclearOutcome'
import { toDateOnly } from '../format/date'
import { useToday } from '../time/today'
import { DueDateFields } from './DueDateFields'
import { firstDueDateOf, upcomingDueDates, type DueAnswers } from './firstDueDate'
import { useCreateBill } from './useCreateBill'

const digits = (text: string) => text.replace(/\D/g, '')
/**
 * An older API ignores `first_due_date` and starts at the next due date. Unless that
 * is what was asked for, the reserved amount is then wrong, and the user must know.
 */
function honoursFirstDueDate(
  bill: { first_due_date?: string; due_day: number },
  requested: string | undefined,
  today: Date,
): boolean {
  if (bill.first_due_date) return bill.first_due_date.slice(0, 10) === requested
  return requested === toDateOnly(upcomingDueDates(bill.due_day, today)[0])
}

export function BillForm({ onClose }: { onClose: () => void }) {
  const router = useRouter()
  const accounts = useAccounts()
  const categories = useCategories('expense')
  const today = useToday()
  const createBill = useCreateBill()
  const [name, setName] = useState('')
  const [amount, setAmount] = useState(0)
  const [due, setDue] = useState<DueAnswers>({ dayText: '' })
  const [reminderText, setReminderText] = useState('3')
  const [categoryId, setCategoryId] = useState<string>()
  const [chosenAccount, setAccountId] = useState<string>()

  if (!accounts.data || !categories.data) {
    return accounts.isError || categories.isError ? (
      <ErrorState
        what="akun dan kategori"
        onRetry={() => {
          void accounts.refetch()
          void categories.refetch()
        }}
        retrying={accounts.isFetching || categories.isFetching}
      />
    ) : (
      <SkeletonRows />
    )
  }
  if (accounts.data.length === 0) {
    return (
      <EmptyState
        title="Tambahkan akun dulu"
        body="Tagihan perlu tahu dari akun mana kamu membayarnya."
        action="Buka akun"
        onAction={() => router.push('/(app)/accounts')}
      />
    )
  }
  if (createBill.error?.outcomeUnknown) {
    return (
      <UnclearOutcome leaveLabel="Lihat daftar tagihan" onLeave={onClose}>
        {`Belum ada jawaban dari server, jadi belum pasti ${name.trim()} tersimpan. Periksa daftar tagihan dulu sebelum menambahkannya lagi, supaya tidak tercatat dua kali.`}
      </UnclearOutcome>
    )
  }

  if (createBill.data && !honoursFirstDueDate(createBill.data, createBill.variables.first_due_date, today)) {
    return (
      <UnclearOutcome leaveLabel="Lihat daftar tagihan" onLeave={onClose}>
        {due.overdue === 'yes'
          ? `${name.trim()} tersimpan, tetapi server belum bisa mencatat yang terlambat. Uang untuk tunggakannya belum disisihkan, jadi angka aman belanja lebih tinggi dari seharusnya.`
          : `${name.trim()} tersimpan, tetapi server belum bisa mencatat bahwa jatuh tempo berikutnya sudah dibayar. Uangnya masih disisihkan, jadi angka aman belanja lebih rendah dari seharusnya.`}
      </UnclearOutcome>
    )
  }

  const accountId = accounts.data.length === 1 ? accounts.data[0].id : chosenAccount
  const firstDueDate = firstDueDateOf(due, today)
  const reminderDays = Number(reminderText)
  const reminderValid = reminderText !== '' && reminderDays <= 90
  const canSave =
    name.trim() !== '' &&
    amount > 0 &&
    !!firstDueDate &&
    reminderValid &&
    !!categoryId &&
    !!accountId &&
    !createBill.isPending

  function handleSave() {
    if (!canSave || !categoryId || !accountId) return
    createBill.mutate(
      {
        name: name.trim(),
        amount,
        due_day: Number(due.dayText),
        frequency: 'monthly',
        category_id: categoryId,
        account_id: accountId,
        reminder_days: reminderDays,
        first_due_date: firstDueDate,
      },
      {
        onSuccess: (bill) => {
          if (honoursFirstDueDate(bill, firstDueDate, today)) onClose()
        },
      },
    )
  }

  return (
    <YStack gap="$5">
      <SectionHeading>Tambah tagihan bulanan</SectionHeading>
      <YStack gap="$1">
        <FieldLabel htmlFor="bill-name">Nama tagihan</FieldLabel>
        <TextField
          id="bill-name"
          value={name}
          onChangeText={setName}
          maxLength={100}
          placeholder="Contoh: Listrik, sewa rumah"
        />
      </YStack>
      <YStack gap="$1">
        <FieldLabel htmlFor="bill-amount">Jumlah setiap bulan (Rp)</FieldLabel>
        <RupiahInput id="bill-amount" value={amount} onChangeValue={setAmount} />
      </YStack>
      <DueDateFields id="bill" value={due} onChange={setDue} />
      <Choices
        id="bill-category"
        label="Kategori"
        options={categories.data.map((category) => ({ value: category.id, label: category.name }))}
        value={categoryId}
        onChange={setCategoryId}
      />
      <Choices
        id="bill-account"
        label="Dibayar dari akun"
        options={accounts.data.map((account) => ({ value: account.id, label: account.name }))}
        value={accountId}
        onChange={setAccountId}
      />
      <YStack gap="$1">
        <FieldLabel htmlFor="bill-reminder">Ingatkan berapa hari sebelumnya</FieldLabel>
        <TextField
          id="bill-reminder"
          keyboardType="number-pad"
          maxLength={2}
          value={reminderText}
          onChangeText={(text) => setReminderText(digits(text))}
        />
        <Meta color={reminderValid ? '$kulit' : '$peringatan'}>
          {reminderValid ? 'Pengingat muncul di halaman Notifikasi.' : 'Isi 0 sampai 90 hari.'}
        </Meta>
      </YStack>
      {createBill.isError ? (
        <ErrorBanner>Tagihan belum tersimpan. Periksa isiannya, lalu coba lagi.</ErrorBanner>
      ) : null}
      <XStack gap="$2">
        <SecondaryButton flex={1} onPress={onClose}>
          <ButtonLabel color="$terjagaTua">Batal</ButtonLabel>
        </SecondaryButton>
        <PrimaryButton
          flex={1}
          disabled={!canSave}
          opacity={canSave ? 1 : 0.5}
          accessibilityState={{ disabled: !canSave }}
          onPress={handleSave}
        >
          <ButtonLabel color="$putih">{createBill.isPending ? 'Menyimpan...' : 'Simpan tagihan'}</ButtonLabel>
        </PrimaryButton>
      </XStack>
    </YStack>
  )
}
