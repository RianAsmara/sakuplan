import { AppState, Text } from 'react-native'
import { act, render, screen } from '@testing-library/react-native'
import { QueryClient, QueryClientProvider, useQuery } from '@tanstack/react-query'
import { toDateOnly } from '../format/date'
import { useToday } from './today'
import { useFreshFigures } from './useFreshFigures'

const load = jest.fn(async () => 1)
let changeState: (status: string) => void

function Figure() {
  useQuery({ queryKey: ['figure'], queryFn: load })
  return <Text>{toDateOnly(useToday())}</Text>
}
function App({ client }: { client: QueryClient }) {
  useFreshFigures(client)
  return (
    <QueryClientProvider client={client}>
      <Figure />
    </QueryClientProvider>
  )
}
const flush = () => act(async () => { await jest.advanceTimersByTimeAsync(10) })

beforeEach(async () => {
  jest.useFakeTimers({ now: new Date(2026, 7, 31, 23, 58) })
  jest.spyOn(AppState, 'addEventListener').mockImplementation(((_: string, listener: never) => {
    changeState = listener
    return { remove: () => undefined }
  }) as never)
  load.mockClear()
  await render(<App client={new QueryClient({ defaultOptions: { queries: { gcTime: Infinity } } })} />)
  await flush()
})
afterEach(() => {
  jest.useRealTimers()
  jest.restoreAllMocks()
})

it('refetches when the app returns to the foreground', async () => {
  const before = load.mock.calls.length
  await act(async () => changeState('background'))
  await flush()
  expect(load).toHaveBeenCalledTimes(before)
  await act(async () => changeState('active'))
  await flush()
  expect(load).toHaveBeenCalledTimes(before + 1)
})

it('refetches and moves to the new day when midnight passes', async () => {
  const before = load.mock.calls.length
  expect(screen.getByText('2026-08-31')).toBeTruthy()
  await act(async () => { await jest.advanceTimersByTimeAsync(60_000) })
  expect(load).toHaveBeenCalledTimes(before)
  await act(async () => { await jest.advanceTimersByTimeAsync(90_000) })
  expect(load).toHaveBeenCalledTimes(before + 1)
  expect(screen.getByText('2026-09-01')).toBeTruthy()
})
