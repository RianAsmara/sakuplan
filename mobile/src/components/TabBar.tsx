import type { BottomTabBarProps } from 'expo-router/tabs'
import { getTokenValue, Text, XStack, YStack } from 'tamagui'
import { useSafeAreaInsets } from 'react-native-safe-area-context'
import { BudgetIcon, HomeIcon, MoreIcon, ReportIcon, TransactionsIcon } from '../icons/src'

const ICONS = {
  home: HomeIcon,
  transactions: TransactionsIcon,
  budgets: BudgetIcon,
  reports: ReportIcon,
  more: MoreIcon,
} as const

const LABELS = {
  home: 'Beranda',
  transactions: 'Transaksi',
  budgets: 'Anggaran',
  reports: 'Laporan',
  more: 'Lainnya',
} as const

export function TabBar({ state, navigation }: BottomTabBarProps) {
  const insets = useSafeAreaInsets()

  return (
    <YStack backgroundColor="$putih" flexShrink={0} borderTopWidth={1} borderTopColor="$hairline">
      <XStack paddingBottom={insets.bottom}>
        {state.routes.map((route, index) => {
          const focused = state.index === index
          const key = route.name as keyof typeof ICONS
          const Icon = ICONS[key]
          const color = focused ? '$terjaga' : '$kulit'

          return (
            <YStack
              key={route.key}
              flex={1}
              alignItems="center"
              gap={4}
              paddingTop={10}
              paddingBottom={10}
              paddingHorizontal={2}
              pressStyle={{ scale: 0.95 }}
              transition="quick"
              accessibilityRole="tab"
              accessibilityState={focused ? { selected: true } : {}}
              onPress={() => {
                const event = navigation.emit({
                  type: 'tabPress',
                  target: route.key,
                  canPreventDefault: true,
                })
                if (!focused && !event.defaultPrevented) navigation.navigate(route.name)
              }}
            >
              {Icon ? <Icon size={24} color={getTokenValue(color, 'color')} /> : null}
              <Text
                fontFamily="$body"
                fontWeight={focused ? '700' : '500'}
                fontSize={13}
                lineHeight={18}
                numberOfLines={1}
                maxFontSizeMultiplier={1.2}
                color={color}
              >
                {LABELS[key] ?? route.name}
              </Text>
            </YStack>
          )
        })}
      </XStack>
    </YStack>
  )
}
