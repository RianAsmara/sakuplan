import { AppState } from 'react-native'
import { act, fireEvent, render, screen } from '@testing-library/react-native'
import * as Updates from 'expo-updates'
import { TamaguiProvider } from 'tamagui'
import tamaguiConfig from '../../tamagui.config'
import { useUnresolvedRequests } from '../api/unresolvedRequests'
import { UpdateNotice } from './UpdateNotice'
import { useUpdateChecks } from './useUpdateChecks'

jest.mock('expo-updates', () => ({
  isEnabled: true,
  useUpdates: jest.fn(),
  reloadAsync: jest.fn(),
  checkForUpdateAsync: jest.fn(),
  fetchUpdateAsync: jest.fn(),
}))
const updates = jest.mocked(Updates)
const pending = (isUpdatePending: boolean) =>
  updates.useUpdates.mockReturnValue({ isUpdatePending } as ReturnType<typeof Updates.useUpdates>)
const notice = () =>
  render(
    <TamaguiProvider config={tamaguiConfig} defaultTheme="light">
      <UpdateNotice />
    </TamaguiProvider>,
  )

beforeEach(() => {
  jest.clearAllMocks()
  useUnresolvedRequests.setState({ keys: [] })
})

describe('UpdateNotice', () => {
  it('shows nothing without a downloaded version', async () => {
    pending(false)
    await notice()
    expect(screen.queryByText('Buka versi baru')).toBeNull()
  })

  it('restarts only when the user asks, and says when that fails', async () => {
    pending(true)
    updates.reloadAsync.mockRejectedValue(new Error('no'))
    await notice()
    expect(updates.reloadAsync).not.toHaveBeenCalled()
    await fireEvent.press(screen.getByText('Buka versi baru'))
    expect(await screen.findByText(/belum bisa dibuka/)).toBeTruthy()
  })

  it('waits while a money request has an unknown outcome', async () => {
    pending(true)
    useUnresolvedRequests.setState({ keys: ['k'] })
    await notice()
    expect(screen.queryByText('Buka versi baru')).toBeNull()
  })
})

describe('useUpdateChecks', () => {
  const globals = globalThis as unknown as { __DEV__: boolean }
  afterEach(() => {
    globals.__DEV__ = true
    jest.restoreAllMocks()
  })

  it('downloads on return to the foreground, at most every 10 minutes', async () => {
    globals.__DEV__ = false
    let now = 1_000_000
    jest.spyOn(Date, 'now').mockImplementation(() => now)
    let change: (status: 'active' | 'background') => void = () => undefined
    jest.spyOn(AppState, 'addEventListener').mockImplementation((_, listener) => {
      change = listener as typeof change
      return { remove: jest.fn() } as unknown as ReturnType<typeof AppState.addEventListener>
    })
    updates.checkForUpdateAsync.mockResolvedValue({ isAvailable: true } as Updates.UpdateCheckResult)
    function Checks() {
      useUpdateChecks()
      return null
    }
    await render(<Checks />)
    await act(async () => change('active'))
    expect(updates.checkForUpdateAsync).not.toHaveBeenCalled()
    now += 11 * 60_000
    await act(async () => change('active'))
    await act(async () => change('active'))
    expect(updates.checkForUpdateAsync).toHaveBeenCalledTimes(1)
    expect(updates.fetchUpdateAsync).toHaveBeenCalledTimes(1)
    now += 11 * 60_000
    updates.checkForUpdateAsync.mockRejectedValue(new Error('offline'))
    await act(async () => change('active'))
    expect(updates.fetchUpdateAsync).toHaveBeenCalledTimes(1)
  })
})
