import { SafeAreaView } from 'react-native-safe-area-context'
import { ScrollView, Spinner, View, XStack, YStack } from 'tamagui'
import { DetailHeader } from '../../src/components/AppHeader'
import { ErrorBanner } from '../../src/components/ErrorBanner'
import {
  Body,
  BodyS,
  InlineAction,
  LedgerRow,
  Meta,
  Screen,
  SectionHeading,
  Toggle,
} from '../../src/components/primitives'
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
      opacity={read ? 0.6 : 1}
      pressStyle={{ opacity: 0.7 }}
      disabled={read}
      onPress={onPress}
      accessibilityRole="button"
      accessibilityLabel={`${read ? 'Sudah dibaca' : 'Belum dibaca'}: ${notification.message}`}
    >
      <View
        width={7}
        height={7}
        borderRadius={3.5}
        marginTop={6}
        flexShrink={0}
        backgroundColor={read ? '$kulit' : '$peringatan'}
      />
      <BodyS flex={1} fontWeight={read ? '400' : '500'}>
        {notification.message}
      </BodyS>
    </LedgerRow>
  )
}

function NotificationList() {
  const notifications = useNotifications()
  const markRead = useMarkNotificationRead()
  const items = flattenNotifications(notifications.data)

  if (notifications.isLoading) {
    return (
      <YStack alignItems="center" paddingTop="$6">
        <Spinner size="large" color="$terjaga" />
      </YStack>
    )
  }
  if (!notifications.data) {
    return <Meta color="$peringatan">Gagal memuat notifikasi. Coba lagi nanti.</Meta>
  }
  if (items.length === 0) {
    return <Meta textAlign="center">Belum ada notifikasi.</Meta>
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
        <YStack alignItems="center" paddingVertical="$3" gap="$2">
          {notifications.isFetchNextPageError ? (
            <Meta color="$peringatan">Gagal memuat notifikasi berikutnya.</Meta>
          ) : null}
          <InlineAction
            hitSlop={{ top: 14, bottom: 14, left: 14, right: 14 }}
            accessibilityRole="button"
            disabled={notifications.isFetchingNextPage}
            opacity={notifications.isFetchingNextPage ? 0.5 : 1}
            onPress={() => void notifications.fetchNextPage()}
          >
            {notifications.isFetchingNextPage ? 'Memuat...' : 'Muat lebih banyak'}
          </InlineAction>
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
            <LedgerRow key={type} pv={9} gap="$3">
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
        <Meta color="$peringatan">Gagal memuat pengaturan notifikasi. Coba lagi nanti.</Meta>
      ) : (
        <XStack justifyContent="center" paddingVertical="$3">
          <Spinner color="$terjaga" />
        </XStack>
      )}
    </YStack>
  )
}

export default function NotificationsScreen() {
  return (
    <SafeAreaView style={{ flex: 1, backgroundColor: '#F7F8F4' }} edges={['top']}>
      <DetailHeader title="Notifikasi" />
      <ScrollView flex={1} backgroundColor="$kertas">
        <Screen gap="$7">
          <NotificationList />
          <PreferencesSection />
        </Screen>
      </ScrollView>
    </SafeAreaView>
  )
}
