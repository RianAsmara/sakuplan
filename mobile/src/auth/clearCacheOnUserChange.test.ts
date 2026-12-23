import { QueryClient } from '@tanstack/react-query'
import { clearCacheOnUserChange } from './clearCacheOnUserChange'
import { useAuthStore } from './store'

const user = (id: string) => ({ id }) as never

describe('clearCacheOnUserChange', () => {
  let queryClient: QueryClient
  let unsubscribe: () => void

  beforeEach(() => {
    useAuthStore.setState({ accessToken: 'token', user: user('u1') })
    queryClient = new QueryClient({ defaultOptions: { queries: { gcTime: Infinity } } })
    queryClient.setQueryData(['notifications', 'list'], ['private'])
    unsubscribe = clearCacheOnUserChange(queryClient)
  })

  afterEach(() => unsubscribe())

  it('drops cached data when the session expires', () => {
    useAuthStore.getState().clearSession()
    expect(queryClient.getQueryData(['notifications', 'list'])).toBeUndefined()
  })

  it('keeps cached data when the same user gets a new access token', () => {
    useAuthStore.getState().setSession('new-token', user('u1'))
    expect(queryClient.getQueryData(['notifications', 'list'])).toEqual(['private'])
  })
})
