import type { ReactNode } from 'react'
import { SafeAreaView } from 'react-native-safe-area-context'
import { getTokenValue, type YStackProps } from 'tamagui'
import { DetailHeader } from './AppHeader'
import { FigureNotices } from './FigureNotices'
import { KeyboardScroll } from './KeyboardScroll'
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
      <KeyboardScroll>
        <Screen {...rest}>
          <FigureNotices />
          {children}
        </Screen>
      </KeyboardScroll>
    </SafeAreaView>
  )
}
