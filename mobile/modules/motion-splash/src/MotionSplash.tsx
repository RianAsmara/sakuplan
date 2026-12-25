import { useEffect } from 'react'
import { Image, View } from 'react-native'
import type { MotionSplashProps } from './MotionSplash.types'

/** There is a native motion on Android only; elsewhere this is a still picture. */
export function MotionSplash({ playing, onFinish }: MotionSplashProps) {
  useEffect(() => {
    if (playing) onFinish()
  }, [playing, onFinish])
  return (
    <View style={{ flex: 1, alignItems: 'center', justifyContent: 'center' }}>
      <Image source={require('../../../assets/splash-icon.png')} style={{ width: 192, height: 192 }} />
    </View>
  )
}
