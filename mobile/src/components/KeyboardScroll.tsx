import type { ReactNode } from 'react'
import { KeyboardAvoidingView } from 'react-native'
import { ScrollView } from 'tamagui'

/**
 * A scrolling screen body that stays above the keyboard. Android draws the app
 * edge to edge and no longer shrinks it for the keyboard, so both platforms need
 * the padding. Place it directly in the element that starts at the top of the
 * window: the padding is measured from there.
 */
export function KeyboardScroll({ children }: { children: ReactNode }) {
  return (
    <KeyboardAvoidingView style={{ flex: 1 }} behavior="padding">
      <ScrollView
        flex={1}
        contentContainerStyle={{ flexGrow: 1 }}
        keyboardShouldPersistTaps="handled"
      >
        {children}
      </ScrollView>
    </KeyboardAvoidingView>
  )
}
