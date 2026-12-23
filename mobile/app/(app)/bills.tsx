import { YStack } from 'tamagui'
import { BillItem } from '../../src/bills/BillItem'
import { BillPaymentNotice } from '../../src/bills/BillPaymentNotice'
import { billStatus } from '../../src/bills/billStatus'
import { useBills } from '../../src/bills/useBills'
import { usePayBill } from '../../src/bills/usePayBill'
import { AppScreen } from '../../src/components/AppScreen'
import { EmptyState, ErrorState, SkeletonRows } from '../../src/components/states'

export default function BillsScreen() {
  const bills = useBills()
  const payment = usePayBill()
  const now = new Date()
  // Inactive bills have no due date and go last.
  const sorted = [...(bills.data ?? [])].sort((a, b) =>
    (a.next_due_date ?? '9999').localeCompare(b.next_due_date ?? '9999'),
  )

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
        />
      ) : (
        <YStack>
          {sorted.map((bill) => (
            <BillItem
              key={bill.id}
              bill={bill}
              status={billStatus(bill.next_due_date, now)}
              paying={payment.payingId === bill.id}
              disabled={payment.payingId !== null}
              onPay={() => payment.pay(bill)}
            />
          ))}
        </YStack>
      )}
    </AppScreen>
  )
}
