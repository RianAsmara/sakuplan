import { requireNativeView } from 'expo'
import type { ViewProps } from 'react-native'
import type { MotionSplashProps } from './MotionSplash.types'

const NativeView = requireNativeView<ViewProps & MotionSplashProps>('MotionSplash')

/** Runs on Android's own thread, so it stays smooth while the app starts. */
export function MotionSplash(props: MotionSplashProps) {
  return <NativeView {...props} style={{ flex: 1 }} />
}
