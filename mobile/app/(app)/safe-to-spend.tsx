import { XStack, YStack } from 'tamagui'
import { useSafeToSpend } from '../../src/budgets/useSafeToSpend'
import { AppScreen } from '../../src/components/AppScreen'
import { Amount, Body, Meta } from '../../src/components/primitives'
import { ErrorState, SkeletonRows } from '../../src/components/states'
import { formatRupiah } from '../../src/format/money'

function Line({ label, detail, amount }: { label: string; detail?: string; amount: string }) {
  return (
    <XStack
      justifyContent="space-between"
      gap="$3"
      paddingVertical={14}
      borderTopWidth={1}
      borderTopColor="$hairline"
    >
      <YStack flex={1}>
        <Body>{label}</Body>
        {detail ? <Meta>{detail}</Meta> : null}
      </YStack>
      <Amount>{amount}</Amount>
    </XStack>
  )
}

export default function SafeToSpendScreen() {
  const safeToSpend = useSafeToSpend()
  const data = safeToSpend.data

  return (
    <AppScreen title="Rincian aman belanja" gap="$5">
      {data ? (
        <>
          <YStack>
            <Meta>{data.until_payday < 0 ? 'Kurang sampai gajian' : 'Aman dibelanjakan hari ini'}</Meta>
            <Amount size="xl" color={data.until_payday < 0 ? '$peringatan' : '$terjaga'}>
              {formatRupiah(data.until_payday < 0 ? -data.until_payday : data.daily)}
            </Amount>
            {data.until_payday < 0 ? null : (
              <Meta marginTop={2}>
                {`${formatRupiah(data.until_payday)} dibagi ${data.days_remaining} hari, termasuk hari ini dan hari gajian.`}
              </Meta>
            )}
          </YStack>

          <YStack>
            <Line
              label="Saldo tersedia"
              detail="Tunai, bank, dan e-wallet"
              amount={formatRupiah(data.liquid_balance)}
            />
            <Line
              label="Tagihan belum dibayar"
              detail="Yang terlambat dan yang jatuh tempo sampai gajian"
              amount={formatRupiah(-data.upcoming_bills)}
            />
            <Line
              label="Sisa komitmen tabungan"
              detail="Berkurang saat kamu mengisi target tabungan"
              amount={formatRupiah(-data.remaining_savings_commitment)}
            />
            <Line
              label="Batas aman minimum"
              detail="Cadangan yang kamu atur di profil"
              amount={formatRupiah(-data.minimum_buffer)}
            />
            <XStack
              justifyContent="space-between"
              gap="$3"
              paddingVertical={14}
              borderTopWidth={2}
              borderTopColor="$tinta"
            >
              <Body flex={1} fontWeight="700">
                Aman sampai gajian
              </Body>
              <Amount size="l" color={data.until_payday < 0 ? '$peringatan' : '$terjaga'}>
                {formatRupiah(data.until_payday)}
              </Amount>
            </XStack>
          </YStack>
        </>
      ) : safeToSpend.isError ? (
        <ErrorState
          what="rincian"
          onRetry={() => void safeToSpend.refetch()}
          retrying={safeToSpend.isFetching}
        />
      ) : (
        <SkeletonRows rows={5} />
      )}
    </AppScreen>
  )
}
