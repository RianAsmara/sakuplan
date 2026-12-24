import type { ReactNode } from 'react'
import { KeyboardAvoidingView, Platform } from 'react-native'
import { SafeAreaView } from 'react-native-safe-area-context'
import { getTokenValue, ScrollView, type YStackProps } from 'tamagui'
import { DetailHeader } from './AppHeader'
import { FigureNotices } from './FigureNotices'
import { Screen } from './primitives'

/** A scrolling screen under the status bar. With `title` it gets the back header. */
export function AppScreen({
  title,
  children,
  ...rest
}: YStackProps & { title?: string; children: ReactNode }) {
  return (
    <SafeAreaView
      style={{ flex: 1, backgroundColor: getTokenValue('$kertas', 'color') }}
      edges={['top']}
    >
      {title ? <DetailHeader title={title} /> : null}
      <KeyboardAvoidingView
        style={{ flex: 1 }}
        behavior={Platform.OS === 'ios' ? 'padding' : undefined}
      >
        <ScrollView
          flex={1}
          contentContainerStyle={{ flexGrow: 1 }}
          keyboardShouldPersistTaps="handled"
        >
          <Screen {...rest}>
            <FigureNotices />
            {children}
          </Screen>
        </ScrollView>
      </KeyboardAvoidingView>
    </SafeAreaView>
  )
}
