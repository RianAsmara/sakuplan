import type { ReactNode } from 'react'
import { XStack, YStack } from 'tamagui'
import { Amount, Body, ButtonLabel, Meta, SecondaryButton } from '../components/primitives'
import { formatRupiah } from '../format/money'
import type { components } from '../api/client'
import type { BillStatus } from './billStatus'

type Bill = components['schemas']['Bill']

/** One bill with its due date and, when it can be paid, the button for it. */
export function BillItem({
  bill,
  status,
  paying,
  disabled,
  onPay,
  children,
}: {
  bill: Bill
  status: BillStatus
  paying: boolean
  disabled: boolean
  onPay: () => void
  children?: ReactNode
}) {
  return (
    <YStack gap="$3" paddingVertical={14} borderTopWidth={1} borderTopColor="$hairline">
      <XStack justifyContent="space-between" gap="$3">
        <YStack flex={1}>
          <Body fontWeight="500">{bill.name}</Body>
          <Meta color={status.needsAttention ? '$peringatan' : '$kulit'}>{status.label}</Meta>
        </YStack>
        <Amount>{formatRupiah(bill.amount)}</Amount>
      </XStack>
      {status.payable ? (
        <SecondaryButton
          disabled={disabled}
          opacity={disabled ? 0.5 : 1}
          onPress={onPay}
          accessibilityLabel={`Tandai ${bill.name} lunas`}
        >
          <ButtonLabel color="$terjagaTua">{paying ? 'Menandai...' : 'Tandai lunas'}</ButtonLabel>
        </SecondaryButton>
      ) : null}
      {children}
    </YStack>
  )
}
