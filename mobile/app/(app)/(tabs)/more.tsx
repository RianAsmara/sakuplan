import type { ReactNode } from 'react'
import { useRouter } from 'expo-router'
import { ChevronRight } from '@tamagui/lucide-icons-2'
import { SafeAreaView } from 'react-native-safe-area-context'
import { getTokenValue, ScrollView, XStack, YStack } from 'tamagui'
import { TabHeader } from '../../../src/components/AppHeader'
import { Body, GroupLabel, Screen } from '../../../src/components/primitives'
import { useUnreadCount } from '../../../src/notifications/useUnreadCount'
import { useBudgetSuggestions } from '../../../src/suggestions/useBudgetSuggestions'
import {
  AccountIcon,
  AiSuggestionIcon,
  BillIcon,
  GoalIcon,
  NotificationIcon,
  PrivacyIcon,
  ProfileIcon,
} from '../../../src/icons/src'

function NavRow({
  icon,
  label,
  count = 0,
  countColor = '$kulit',
  onPress,
}: {
  icon: ReactNode
  label: string
  /** Shown before the chevron; hidden at zero. */
  count?: number
  countColor?: string
  onPress: () => void
}) {
  return (
    <XStack
      alignItems="center"
      justifyContent="space-between"
      paddingVertical="$3.5"
      borderTopWidth={1}
      borderTopColor="$hairline"
      onPress={onPress}
      pressStyle={{ opacity: 0.7 }}
    >
      <XStack alignItems="center" gap="$2.5">
        {icon}
        <Body>{label}</Body>
      </XStack>
      <XStack alignItems="center" gap="$1">
        {count > 0 ? <Body color={countColor}>{count}</Body> : null}
        <ChevronRight size={16} color={count > 0 ? countColor : '$kulit'} />
      </XStack>
    </XStack>
  )
}

export default function MoreScreen() {
  const router = useRouter()
  const suggestions = useBudgetSuggestions()
  const unread = useUnreadCount()

  return (
    <SafeAreaView style={{ flex: 1, backgroundColor: '#F7F8F4' }} edges={['top']}>
      <ScrollView flex={1} backgroundColor="$kertas">
        <Screen gap="$5">
          <TabHeader title="Lainnya" />

          <YStack>
            <GroupLabel marginBottom="$1">AKUN</GroupLabel>
            <NavRow
              icon={<ProfileIcon size={16} />}
              label="Profil & preferensi"
              onPress={() => router.push('/(app)/profile')}
            />
            <NavRow
              icon={<AccountIcon size={16} />}
              label="Akun & saldo"
              onPress={() => router.push('/(app)/accounts')}
            />
          </YStack>

          <YStack>
            <GroupLabel marginBottom="$1">PERENCANAAN</GroupLabel>
            <NavRow
              icon={<BillIcon size={16} />}
              label="Tagihan berulang"
              onPress={() => router.push('/(app)/bills')}
            />
            <NavRow
              icon={<GoalIcon size={16} />}
              label="Target tabungan"
              onPress={() => router.push('/(app)/goals')}
            />
            <NavRow
              icon={<AiSuggestionIcon size={16} color={getTokenValue('$leluasa', 'color')} />}
              label="Rekomendasi AI"
              count={suggestions.data?.length}
              countColor="$leluasa"
              onPress={() => router.push('/(app)/ai-review')}
            />
          </YStack>

          <YStack>
            <GroupLabel marginBottom="$1">APLIKASI</GroupLabel>
            <NavRow
              icon={<NotificationIcon size={16} />}
              label="Notifikasi"
              count={unread.data}
              onPress={() => router.push('/(app)/notifications')}
            />
            <NavRow
              icon={<PrivacyIcon size={16} />}
              label="Privasi & keamanan"
              onPress={() => router.push('/(app)/privacy')}
            />
          </YStack>
        </Screen>
      </ScrollView>
    </SafeAreaView>
  )
}
