import { AxiosError } from 'axios'
import { useAuthStore } from '../auth/store'
import { api } from './client'
import { postOnce } from './postOnce'

jest.mock('./client', () => ({ api: { post: jest.fn() } }))
let mockKeys = 0
jest.mock('./idempotencyKey', () => ({ generateIdempotencyKey: () => `key-${++mockKeys}` }))

const post = api.post as jest.Mock
const failWith = (status?: number) =>
  new AxiosError('failed', undefined, undefined, undefined, status ? ({ status } as never) : undefined)
const sent = () => post.mock.calls.map(([, body, config]) => [body, config.headers['Idempotency-Key']])

describe('postOnce', () => {
  let coffee: { amount: number; note: string }

  beforeEach(() => {
    post.mockReset()
    // A session of its own, so no attempt carries over from another test.
    useAuthStore.getState().clearSession()
    coffee = { amount: 20_000, note: 'kopi' }
  })

  it.each([undefined, 500, 503, 408, 409])(
    'repeats the same key and body when the outcome is unknown (%s)',
    async (status) => {
      post.mockRejectedValueOnce(failWith(status)).mockResolvedValueOnce({ data: 'saved' })

      await expect(postOnce('/tx', { ...coffee, at: '10:00' }, coffee)).rejects.toBeDefined()
      await expect(postOnce('/tx', { ...coffee, at: '10:01' }, coffee)).resolves.toBe('saved')

      const [first, second] = sent()
      expect(second).toEqual(first)
    },
  )

  it('sends a double press once', async () => {
    post.mockResolvedValue({ data: 'saved' })
    await Promise.all([postOnce('/tx', coffee), postOnce('/tx', coffee)])
    expect(post).toHaveBeenCalledTimes(1)
  })

  it.each([
    ['after a success', () => post.mockResolvedValueOnce({ data: 'saved' })],
    ['after the server rejected the request', () => post.mockRejectedValueOnce(failWith(400))],
  ])('uses a new key %s', async (_name, arrange) => {
    arrange()
    post.mockResolvedValueOnce({ data: 'saved' })
    await postOnce('/tx', coffee).catch(() => undefined)
    await postOnce('/tx', coffee)
    const [first, second] = sent()
    expect(second[1]).not.toBe(first[1])
  })

  it('uses a new key for a different amount, a later day and another user', async () => {
    post.mockRejectedValue(failWith())
    const press = (body: unknown) => postOnce('/tx', body).catch(() => undefined)
    await press(coffee)
    await press({ ...coffee, amount: 25_000 })
    jest.spyOn(Date, 'now').mockReturnValue(Date.now() + 24 * 3_600_000)
    await press(coffee)
    useAuthStore.getState().clearSession()
    await press(coffee)
    jest.restoreAllMocks()
    expect(new Set(sent().map(([, key]) => key)).size).toBe(4)
  })
})
