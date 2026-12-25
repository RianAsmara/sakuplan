import { useCallback, useEffect, useRef, useState } from 'react'
import { Animated, StyleSheet } from 'react-native'
import * as SplashScreen from 'expo-splash-screen'
import { getTokenValue } from 'tamagui'
import { MotionSplash } from '../../modules/motion-splash'

/** On a slow connection, show a spinner rather than a splash that looks frozen. */
export const MAX_SPLASH_MS = 4000
/** The motion takes 0.9 s. If the word that it finished never comes, the app opens anyway. */
export const MAX_MOTION_MS = 1500
const FADE_MS = 220

/** Covers the app while it starts. Takes over from the system splash with the same picture. */
export function Splash({ ready, onDone }: { ready: boolean; onDone: () => void }) {
  const [playing, setPlaying] = useState(false)
  const [finished, setFinished] = useState(false)
  const [late, setLate] = useState(false)
  const [opacity] = useState(() => new Animated.Value(1))
  const leaving = finished && (ready || late)

  const done = useRef(onDone)
  useEffect(() => {
    done.current = onDone
  })
  const finish = useCallback(() => setFinished(true), [])

  useEffect(() => {
    const timers = [setTimeout(() => setFinished(true), MAX_MOTION_MS), setTimeout(() => setLate(true), MAX_SPLASH_MS)]
    return () => timers.forEach(clearTimeout)
  }, [])

  useEffect(() => {
    if (!leaving) return
    const fade = Animated.timing(opacity, { toValue: 0, duration: FADE_MS, useNativeDriver: true })
    fade.start(() => done.current())
    return () => fade.stop()
  }, [leaving, opacity])

  return (
    <Animated.View
      testID="splash"
      accessible
      accessibilityLabel="SakuPlan sedang dibuka"
      pointerEvents={leaving ? 'none' : 'auto'}
      style={[StyleSheet.absoluteFill, { backgroundColor: getTokenValue('$terjagaTua', 'color'), opacity }]}
      onLayout={() => {
        // One frame later the same picture is on the screen underneath.
        requestAnimationFrame(() => {
          SplashScreen.hide()
          setPlaying(true)
        })
      }}
    >
      <MotionSplash playing={playing} onFinish={finish} />
    </Animated.View>
  )
}
