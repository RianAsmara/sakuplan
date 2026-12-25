export interface MotionSplashProps {
  playing: boolean
  /** Can come more than once. */
  onFinish: () => void
}
