import type { ReactNode } from 'react'
import { useRouter } from 'expo-router'
import { ChevronRight } from '@tamagui/lucide-icons-2'
import { getTokenValue, XStack, YStack } from 'tamagui'
import { TabHeader } from '../../../src/components/AppHeader'
import { AppScreen } from '../../../src/components/AppScreen'
import { Body, GroupLabel } from '../../../src/components/primitives'
import { useCurrentUser } from '../../../src/auth/useCurrentUser'
import { useUnreadCount } from '../../../src/notifications/useUnreadCount'
import { useBudgetSuggestions } from '../../../src/suggestions/useBudgetSuggestions'
import {
  AccountIcon,
  AiSuggestionIcon,
  BillIcon,
  BudgetIcon,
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
      minHeight={56}
      paddingVertical={14}
      borderTopWidth={1}
      borderTopColor="$hairline"
      onPress={onPress}
      pressStyle={{ opacity: 0.6 }}
      accessibilityRole="button"
    >
      <XStack alignItems="center" gap={14}>
        {icon}
        <Body>{label}</Body>
      </XStack>
      <XStack alignItems="center" gap="$1">
        {count > 0 ? <Body color={countColor}>{count}</Body> : null}
        <ChevronRight size={18} color={count > 0 ? countColor : '$kulit'} />
      </XStack>
    </XStack>
  )
}

export default function MoreScreen() {
  const router = useRouter()
  const suggestions = useBudgetSuggestions()
  const unread = useUnreadCount()
  const { data: user } = useCurrentUser()

  return (
    <AppScreen gap="$6">
          <TabHeader title="Lainnya" />

          <YStack>
            <GroupLabel marginBottom="$1">Akun</GroupLabel>
            <NavRow
              icon={<ProfileIcon size={24} />}
              label="Profil & preferensi"
              onPress={() => router.push('/(app)/profile')}
            />
            <NavRow
              icon={<AccountIcon size={24} />}
              label="Akun & saldo"
              onPress={() => router.push('/(app)/accounts')}
            />
          </YStack>

          <YStack>
            <GroupLabel marginBottom="$1">Perencanaan</GroupLabel>
            {user && user.onboarding_status !== 'completed' ? (
              <NavRow
                icon={<BudgetIcon size={24} />}
                label={user.onboarding_status === 'incomplete' ? 'Lengkapi rencana pertama' : 'Buat rencana pertama'}
                onPress={() => router.push('/(app)/onboarding')}
              />
            ) : null}
            <NavRow
              icon={<BillIcon size={24} />}
              label="Tagihan berulang"
              onPress={() => router.push('/(app)/bills')}
            />
            <NavRow
              icon={<GoalIcon size={24} />}
              label="Target tabungan"
              onPress={() => router.push('/(app)/goals')}
            />
            <NavRow
              icon={<AiSuggestionIcon size={24} color={getTokenValue('$leluasaTeks', 'color')} />}
              label="Usulan anggaran"
              count={suggestions.data?.length}
              countColor="$leluasaTeks"
              onPress={() => router.push('/(app)/ai-review')}
            />
          </YStack>

          <YStack>
            <GroupLabel marginBottom="$1">Aplikasi</GroupLabel>
            <NavRow
              icon={<NotificationIcon size={24} />}
              label="Notifikasi"
              count={unread.data}
              onPress={() => router.push('/(app)/notifications')}
            />
            <NavRow
              icon={<PrivacyIcon size={24} />}
              label="Privasi & keamanan"
              onPress={() => router.push('/(app)/privacy')}
            />
          </YStack>
    </AppScreen>
  )
}
