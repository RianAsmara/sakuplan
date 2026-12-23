import { XStack, YStack } from 'tamagui'
import { moneyErrorMessage } from '../api/errors'
import { ErrorBanner } from '../components/ErrorBanner'
import { BodyS, InlineAction } from '../components/primitives'
import type { usePayBill } from './usePayBill'

/** The result of the last "Tandai lunas" press, with its undo. */
export function BillPaymentNotice({ payment }: { payment: ReturnType<typeof usePayBill> }) {
  const { lastPaid, undo, undoing, payError, undoError } = payment
  if (!lastPaid && !payError) return null

  return (
    <YStack gap="$2" accessibilityLiveRegion="polite">
      {payError ? (
        <ErrorBanner>
          {moneyErrorMessage(payError, 'Tagihan belum ditandai lunas. Muat ulang, lalu coba lagi.')}
        </ErrorBanner>
      ) : null}
      {lastPaid ? (
        <XStack
          alignItems="center"
          gap="$3"
          backgroundColor="$lapis"
          borderRadius={10}
          paddingLeft={14}
        >
          <BodyS flex={1} paddingVertical={12}>{`${lastPaid.name} ditandai lunas.`}</BodyS>
          <XStack
            minHeight={48}
            alignItems="center"
            paddingHorizontal={14}
            disabled={undoing}
            opacity={undoing ? 0.5 : 1}
            onPress={undo}
            accessibilityRole="button"
            accessibilityLabel={`Batalkan pembayaran ${lastPaid.name}`}
          >
            <InlineAction>{undoing ? 'Membatalkan...' : 'Batalkan'}</InlineAction>
          </XStack>
        </XStack>
      ) : null}
      {undoError ? (
        <ErrorBanner>
          {moneyErrorMessage(undoError, 'Pembayaran belum dibatalkan. Coba dari riwayat transaksi.')}
        </ErrorBanner>
      ) : null}
    </YStack>
  )
}
