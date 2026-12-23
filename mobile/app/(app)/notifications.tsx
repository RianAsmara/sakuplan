import { View, YStack } from 'tamagui'
import { AppScreen } from '../../src/components/AppScreen'
import { ErrorBanner } from '../../src/components/ErrorBanner'
import {
  Body,
  ButtonLabel,
  LedgerRow,
  Meta,
  SecondaryButton,
  SectionHeading,
  Toggle,
} from '../../src/components/primitives'
import { EmptyState, ErrorState, SkeletonRows } from '../../src/components/states'
import { flattenNotifications, type Notification } from '../../src/notifications/notificationPages'
import { NOTIFICATION_TYPES, notificationTypeLabel } from '../../src/notifications/preferenceLabels'
import { useMarkNotificationRead } from '../../src/notifications/useMarkNotificationRead'
import { useNotificationPreferences } from '../../src/notifications/useNotificationPreferences'
import { useNotifications } from '../../src/notifications/useNotifications'
import { useUpdateNotificationPreference } from '../../src/notifications/useUpdateNotificationPreference'

function NotificationRow({
  notification,
  onPress,
}: {
  notification: Notification
  onPress: () => void
}) {
  const read = notification.read_at !== null
  return (
    <LedgerRow
      pv={14}
      gap={10}
      alignItems="flex-start"
      justifyContent="flex-start"
      pressStyle={{ opacity: 0.7 }}
      disabled={read}
      onPress={onPress}
      accessibilityRole="button"
      accessibilityLabel={`${read ? 'Sudah dibaca' : 'Belum dibaca'}: ${notification.message}`}
    >
      <View
        width={8}
        height={8}
        borderRadius={4}
        marginTop={8}
        flexShrink={0}
        backgroundColor={read ? 'transparent' : '$terjaga'}
      />
      <Body flex={1} color={read ? '$kulit' : '$tinta'} fontWeight={read ? '400' : '600'}>
        {notification.message}
      </Body>
    </LedgerRow>
  )
}

function NotificationList() {
  const notifications = useNotifications()
  const markRead = useMarkNotificationRead()
  const items = flattenNotifications(notifications.data)

  if (notifications.isLoading) {
    return (
      <SkeletonRows />
    )
  }
  if (!notifications.data) {
    return (
      <ErrorState
        what="notifikasi"
        onRetry={() => void notifications.refetch()}
        retrying={notifications.isFetching}
      />
    )
  }
  if (items.length === 0) {
    return (
      <EmptyState
        title="Belum ada notifikasi"
        body="Pengingat tagihan dan peringatan anggaran akan muncul di sini."
      />
    )
  }
  return (
    <YStack>
      {markRead.isError ? (
        <ErrorBanner>Gagal menandai notifikasi. Coba lagi.</ErrorBanner>
      ) : null}
      {items.map((item) => (
        <NotificationRow
          key={item.id}
          notification={item}
          onPress={() => markRead.mutate(item.id)}
        />
      ))}
      {/* A button, not infinite scroll: the preferences sit below this list
          and must stay reachable. */}
      {notifications.hasNextPage ? (
        <YStack paddingVertical="$3" gap="$2">
          {notifications.isFetchNextPageError ? (
            <Meta color="$peringatan">Gagal memuat notifikasi berikutnya.</Meta>
          ) : null}
          <SecondaryButton
            disabled={notifications.isFetchingNextPage}
            opacity={notifications.isFetchingNextPage ? 0.5 : 1}
            onPress={() => void notifications.fetchNextPage()}
          >
            <ButtonLabel color="$terjagaTua">
              {notifications.isFetchingNextPage ? 'Memuat...' : 'Muat lebih banyak'}
            </ButtonLabel>
          </SecondaryButton>
        </YStack>
      ) : null}
    </YStack>
  )
}

function PreferencesSection() {
  const preferences = useNotificationPreferences()
  const update = useUpdateNotificationPreference()
  const values = preferences.data

  return (
    <YStack gap="$2">
      <SectionHeading>Atur notifikasi</SectionHeading>
      {update.isError ? (
        <ErrorBanner>Gagal menyimpan pengaturan notifikasi. Coba lagi.</ErrorBanner>
      ) : null}
      {values ? (
        <YStack>
          {NOTIFICATION_TYPES.map((type) => (
            <LedgerRow key={type} pv={14} gap="$3">
              <Body flex={1}>{notificationTypeLabel(type)}</Body>
              <Toggle
                value={values[type]}
                accessibilityLabel={notificationTypeLabel(type)}
                onValueChange={(enabled) => update.mutate({ type, enabled })}
              />
            </LedgerRow>
          ))}
        </YStack>
      ) : preferences.isError ? (
        <ErrorState
          what="pengaturan notifikasi"
          onRetry={() => void preferences.refetch()}
          retrying={preferences.isFetching}
        />
      ) : (
        <SkeletonRows rows={3} />
      )}
    </YStack>
  )
}

export default function NotificationsScreen() {
  return (
    <AppScreen title="Notifikasi" gap="$8" paddingTop={8}>
      <NotificationList />
      <PreferencesSection />
    </AppScreen>
  )
}
