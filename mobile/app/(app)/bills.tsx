import { useState } from 'react'
import { YStack } from 'tamagui'
import { BillForm } from '../../src/bills/BillForm'
import { BillItem } from '../../src/bills/BillItem'
import { BillPaymentNotice } from '../../src/bills/BillPaymentNotice'
import { billStatus } from '../../src/bills/billStatus'
import { StopBill } from '../../src/bills/StopBill'
import { useBills } from '../../src/bills/useBills'
import { usePayBill } from '../../src/bills/usePayBill'
import { AppScreen } from '../../src/components/AppScreen'
import { ButtonLabel, PrimaryButton } from '../../src/components/primitives'
import { EmptyState, ErrorState, SkeletonRows } from '../../src/components/states'
import { useToday } from '../../src/time/today'

export default function BillsScreen() {
  const bills = useBills()
  const payment = usePayBill()
  const now = useToday()
  const [creating, setCreating] = useState(false)
  // Inactive bills have no due date and go last.
  const sorted = [...(bills.data ?? [])].sort((a, b) =>
    (a.next_due_date ?? '9999').localeCompare(b.next_due_date ?? '9999'),
  )

  if (creating) {
    return (
      <AppScreen title="Tagihan berulang">
        <BillForm onClose={() => setCreating(false)} />
      </AppScreen>
    )
  }

  return (
    <AppScreen title="Tagihan berulang" gap="$3" paddingTop={8}>
      <BillPaymentNotice payment={payment} />
      {bills.isLoading ? (
        <SkeletonRows />
      ) : bills.isError && !bills.data ? (
        <ErrorState what="tagihan" onRetry={() => void bills.refetch()} retrying={bills.isFetching} />
      ) : sorted.length === 0 ? (
        <EmptyState
          title="Belum ada tagihan berulang"
          body="Tagihan yang terdaftar disisihkan dari angka aman belanja sampai kamu membayarnya."
          action="Tambah tagihan"
          onAction={() => setCreating(true)}
        />
      ) : (
        <YStack>
          {sorted.map((bill) => (
            <BillItem
              key={bill.id}
              bill={bill}
              status={billStatus(bill.next_due_date, now)}
              paying={payment.payingId === bill.id}
              disabled={payment.busy}
              onPay={() => payment.pay(bill)}
            >
              <StopBill bill={bill} />
            </BillItem>
          ))}
          <PrimaryButton marginTop="$3" onPress={() => setCreating(true)}>
            <ButtonLabel color="$putih">Tambah tagihan</ButtonLabel>
          </PrimaryButton>
        </YStack>
      )}
    </AppScreen>
  )
}
