import { useCallback, useSyncExternalStore } from 'react'
import { notifyManager, useQueryClient, type Query } from '@tanstack/react-query'
import { XStack, YStack } from 'tamagui'
import { useUnresolvedRequests } from '../api/unresolvedRequests'
import { useAuthStore } from '../auth/store'
import { BodyS, InlineAction } from './primitives'

/** Shown on screen, but the last refresh failed, so it is older than it looks. */
const isOutdated = (query: Query) =>
  query.isActive() &&
  query.state.status === 'error' &&
  query.state.data !== undefined &&
  query.queryKey[0] !== 'notifications'

export function Notice({ text, action, onPress }: { text: string; action: string; onPress: () => void }) {
  return (
    <YStack
      backgroundColor="$peringatanMuda"
      borderRadius={10}
      paddingHorizontal={14}
      paddingTop={12}
      accessibilityRole="alert"
    >
      <BodyS color="$peringatan">{text}</BodyS>
      <XStack minHeight={48} alignItems="center" onPress={onPress} accessibilityRole="button">
        <InlineAction color="$peringatan">{action}</InlineAction>
      </XStack>
    </YStack>
  )
}

/** Warnings about the figures as a whole. Renders nothing when there are none. */
export function FigureNotices() {
  const client = useQueryClient()
  const outdated = useSyncExternalStore(
    useCallback((onChange) => client.getQueryCache().subscribe(notifyManager.batchCalls(onChange)), [client]),
    () => client.getQueryCache().getAll().some(isOutdated),
  )
  const epoch = useAuthStore((state) => state.sessionEpoch)
  const unresolved = useUnresolvedRequests((state) => state.epoch === epoch && state.keys.length > 0)
  const dismiss = useUnresolvedRequests((state) => state.dismiss)

  if (!outdated && !unresolved) return null
  return (
    <YStack gap="$2">
      {unresolved ? (
        <Notice
          text="Permintaan terakhirmu belum mendapat jawaban yang jelas, jadi belum pasti tersimpan. Periksa riwayat di tab Transaksi sebelum mencatatnya lagi."
          action="Sudah kuperiksa"
          onPress={dismiss}
        />
      ) : null}
      {outdated ? (
        <Notice
          text="Pembaruan terakhir gagal. Angka yang tampil mungkin sudah tidak sesuai."
          action="Muat ulang"
          onPress={() => void client.refetchQueries({ predicate: isOutdated })}
        />
      ) : null}
    </YStack>
  )
}
