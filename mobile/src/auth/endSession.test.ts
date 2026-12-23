import { QueryClient } from '@tanstack/react-query'
import { endSession } from './endSession'
import { clearRefreshToken } from './secureTokens'
import { useAuthStore } from './store'

jest.mock('./secureTokens')

describe('endSession', () => {
  it('clears the refresh token, the access token and every cached query', async () => {
    const queryClient = new QueryClient()
    queryClient.setQueryData(['me'], { id: 'u1' })
    useAuthStore.setState({ accessToken: 'token', user: null, isHydrating: false })

    await endSession(queryClient)

    expect(clearRefreshToken).toHaveBeenCalledTimes(1)
    expect(useAuthStore.getState().accessToken).toBeNull()
    expect(queryClient.getQueryData(['me'])).toBeUndefined()
    queryClient.clear()
  })
})
