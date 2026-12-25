import { act, fireEvent, render, screen } from '@testing-library/react-native'
import * as SplashScreen from 'expo-splash-screen'
import { TamaguiProvider } from 'tamagui'
import tamaguiConfig from '../../tamagui.config'
import { MAX_MOTION_MS, MAX_SPLASH_MS, Splash } from './Splash'

let mockFinish: () => void
let mockPlaying: boolean
jest.mock('expo-splash-screen', () => ({ hide: jest.fn() }))
jest.mock('../../modules/motion-splash', () => ({
  MotionSplash: (props: { playing: boolean; onFinish: () => void }) => {
    mockFinish = props.onFinish
    mockPlaying = props.playing
    return null
  },
}))

const onDone = jest.fn()
const tree = (ready: boolean) => (
  <TamaguiProvider config={tamaguiConfig} defaultTheme="light">
    <Splash ready={ready} onDone={onDone} />
  </TamaguiProvider>
)
const pass = (ms: number) => act(async () => jest.advanceTimersByTime(ms))

beforeEach(() => {
  jest.useFakeTimers()
  jest.clearAllMocks()
})
afterEach(() => jest.useRealTimers())

it('takes over from the system splash, and leaves when the motion ended and the app is ready', async () => {
  const { rerender } = await render(tree(false))
  expect(mockPlaying).toBe(false)
  expect(SplashScreen.hide).not.toHaveBeenCalled()
  await fireEvent(screen.getByTestId('splash'), 'layout', { nativeEvent: { layout: {} } })
  await pass(50)
  expect(SplashScreen.hide).toHaveBeenCalled()
  expect(mockPlaying).toBe(true)
  await act(async () => mockFinish())
  await pass(500)
  expect(onDone).not.toHaveBeenCalled()
  await rerender(tree(true))
  await pass(500)
  expect(onDone).toHaveBeenCalledTimes(1)
})

it('does not cut the motion short when the app is ready at once', async () => {
  await render(tree(true))
  await pass(700)
  expect(onDone).not.toHaveBeenCalled()
  await act(async () => mockFinish())
  await pass(500)
  expect(onDone).toHaveBeenCalledTimes(1)
})

it('never keeps the user waiting for a motion or a connection', async () => {
  await render(tree(true))
  await pass(MAX_MOTION_MS)
  await pass(500)
  expect(onDone).toHaveBeenCalledTimes(1)
  await screen.unmount()
  onDone.mockClear()
  await render(tree(false))
  await pass(MAX_SPLASH_MS - 100)
  expect(onDone).not.toHaveBeenCalled()
  await pass(100)
  await pass(500)
  expect(onDone).toHaveBeenCalledTimes(1)
})
