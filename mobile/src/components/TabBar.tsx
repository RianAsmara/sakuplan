import type { BottomTabBarProps } from 'expo-router/tabs'
import { getTokenValue, Text, XStack, YStack } from 'tamagui'
import { useSafeAreaInsets } from 'react-native-safe-area-context'
import { BudgetIcon, HomeIcon, MoreIcon, ReportIcon, TransactionsIcon } from '../icons/src'
import { DashedRule } from './DashedBox'

/**
 * Custom tab bar. A stock tab bar cannot express this design, because the active
 * indicator is a 2px rule on the TOP EDGE of the tab item — and inactive items carry
 * the same 2px rule in kulit, so the bar reads as a segmented ledger line rather than
 * as a highlighted pill. That segmented line is the point. Do not replace it with a
 * background or an underline.
 */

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
    <YStack backgroundColor="$putih" flexShrink={0}>
      <DashedRule color="#AEB9B2" strokeWidth={1.5} />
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
              gap={3}
              paddingTop={14}
              paddingBottom={12}
              paddingHorizontal={4}
              borderTopWidth={2}
              borderTopColor={color}
              pressStyle={{ scale: 0.95 }}
              transition="quick"
              accessibilityRole="button"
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
              {Icon ? <Icon size={18} color={getTokenValue(color, 'color')} /> : null}
              <Text
                fontFamily="$body"
                fontWeight="500"
                fontSize={11}
                lineHeight={16}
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
