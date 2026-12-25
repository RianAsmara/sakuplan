import { useState } from 'react'
import { useRouter } from 'expo-router'
import { XStack, YStack } from 'tamagui'
import { useAccounts } from '../accounts/useAccounts'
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
  SectionHeading,
} from '../components/primitives'
import { RupiahInput } from '../components/RupiahInput'
import { EmptyState, ErrorState, SkeletonRows } from '../components/states'
import { TextField } from '../components/TextField'
import { UnclearOutcome } from '../components/UnclearOutcome'
import { formatDateID, fromDateOnly, toDateOnly } from '../format/date'
import { useToday } from '../time/today'
import { pastDueDates, upcomingDueDates } from './firstDueDate'
import { useCreateBill } from './useCreateBill'

const digits = (text: string) => text.replace(/\D/g, '')
const dateLabel = (dateOnly: string) => formatDateID(fromDateOnly(dateOnly).toISOString())
const YES_NO: { value: 'yes' | 'no'; label: string }[] = [
  { value: 'no', label: 'Tidak' },
  { value: 'yes', label: 'Ya' },
]
const PAID: typeof YES_NO = [
  { value: 'no', label: 'Belum' },
  { value: 'yes', label: 'Sudah' },
]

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
  const [dueDayText, setDueDayText] = useState('')
  const [reminderText, setReminderText] = useState('3')
  const [overdue, setOverdue] = useState<'yes' | 'no'>()
  const [chosenSince, setOverdueSince] = useState<string>()
  const [paid, setPaid] = useState<'yes' | 'no'>()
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
        {overdue === 'yes'
          ? `${name.trim()} tersimpan, tetapi server belum bisa mencatat yang terlambat. Uang untuk tunggakannya belum disisihkan, jadi angka aman belanja lebih tinggi dari seharusnya.`
          : `${name.trim()} tersimpan, tetapi server belum bisa mencatat bahwa jatuh tempo berikutnya sudah dibayar. Uangnya masih disisihkan, jadi angka aman belanja lebih rendah dari seharusnya.`}
      </UnclearOutcome>
    )
  }

  const accountId = accounts.data.length === 1 ? accounts.data[0].id : chosenAccount
  const dueDay = Number(dueDayText)
  const dueDayValid = dueDay >= 1 && dueDay <= 31
  const past = dueDayValid ? pastDueDates(dueDay, today).map(toDateOnly) : []
  const [next, afterNext] = dueDayValid ? upcomingDueDates(dueDay, today).map(toDateOnly) : []
  // Another due day changes the dates, and an earlier choice may no longer be one of them.
  const overdueSince = past.find((date) => date === chosenSince)
  // No answer is filled in: a wrong guess would leave money unreserved.
  const firstDueDate =
    overdue === 'yes' ? overdueSince : overdue === 'no' && paid ? (paid === 'yes' ? afterNext : next) : undefined
  const reminderDays = Number(reminderText)
  const reminderValid = reminderText !== '' && reminderDays <= 90
  const canSave =
    name.trim() !== '' &&
    amount > 0 &&
    dueDayValid &&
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
        due_day: dueDay,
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
      <YStack gap="$1">
        <FieldLabel htmlFor="bill-due-day">Tanggal jatuh tempo (1 sampai 31)</FieldLabel>
        <TextField
          id="bill-due-day"
          keyboardType="number-pad"
          maxLength={2}
          value={dueDayText}
          onChangeText={(text) => setDueDayText(digits(text))}
        />
        {!dueDayValid && dueDayText !== '' ? (
          <Meta color="$peringatan">Isi tanggal 1 sampai 31.</Meta>
        ) : null}
      </YStack>
      {dueDayValid ? (
        <>
          <Choices
            id="bill-overdue"
            label="Ada yang terlambat dan belum dibayar?"
            options={YES_NO}
            value={overdue}
            onChange={setOverdue}
          />
          {overdue === 'yes' ? (
            <Choices
              id="bill-overdue-since"
              label="Belum dibayar sejak jatuh tempo"
              options={past.map((date) => ({ value: date, label: dateLabel(date) }))}
              value={overdueSince}
              onChange={setOverdueSince}
            />
          ) : overdue === 'no' && next ? (
            <Choices
              id="bill-paid"
              label={`Jatuh tempo ${dateLabel(next)} sudah dibayar?`}
              options={PAID}
              value={paid}
              onChange={setPaid}
            />
          ) : null}
          {firstDueDate ? (
            <Body>
              {overdue === 'yes'
                ? `Semua jatuh tempo sejak ${dateLabel(firstDueDate)} ikut disisihkan sampai kamu menandainya lunas.`
                : `Disisihkan mulai jatuh tempo ${dateLabel(firstDueDate)}.`}
            </Body>
          ) : null}
        </>
      ) : null}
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
