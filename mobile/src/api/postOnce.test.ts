import { AxiosError } from 'axios'
import { failure } from '../testing/renderScreen'
import { api } from './client'
import { leaveAttempts, postOnce, type Attempts } from './postOnce'
import { useUnresolvedRequests } from './unresolvedRequests'

jest.mock('./client', () => ({ api: { post: jest.fn() } }))
let mockKeys = 0
jest.mock('./idempotencyKey', () => ({ generateIdempotencyKey: () => `key-${++mockKeys}` }))

const post = api.post as jest.Mock
const sent = () => post.mock.calls.map(([, body, config]) => [body, config.headers['Idempotency-Key']])
const keys = () => sent().map(([, key]) => key)
const coffee = { amount: 20_000, note: 'kopi' }

describe('postOnce', () => {
  let form: Attempts
  const press = (body: unknown = coffee, attempts = form) =>
    postOnce(attempts, '/tx', body).catch((error) => error)

  beforeEach(() => {
    post.mockReset()
    useUnresolvedRequests.getState().dismiss()
    form = new Map()
  })
  afterEach(() => jest.restoreAllMocks())

  it.each([undefined, 500, 503, 408])(
    'repeats the same key and body when the outcome is unknown (%s)',
    async (status) => {
      post.mockRejectedValueOnce(failure(status)).mockResolvedValueOnce({ data: 'saved' })
      expect(await press({ ...coffee, at: '10:00' })).toMatchObject({ outcomeUnknown: true })
      expect(await press({ ...coffee, at: '10:01' })).toBe('saved')
      expect(sent()[1]).toEqual(sent()[0])
    },
  )

  it('does not know the outcome of a request that timed out', async () => {
    post.mockRejectedValueOnce(new AxiosError('timeout of 30000ms exceeded', AxiosError.ECONNABORTED))
    expect(await press()).toMatchObject({ outcomeUnknown: true })
    await press()
    expect(keys()[1]).toBe(keys()[0])
  })

  it('keeps the key however late the retry is', async () => {
    post.mockRejectedValue(failure())
    await press()
    jest.spyOn(Date, 'now').mockReturnValue(Date.now() + 26 * 3_600_000)
    await press()
    expect(keys()[1]).toBe(keys()[0])
  })

  it('does not swallow the same purchase entered in another form', async () => {
    post.mockRejectedValueOnce(failure()).mockResolvedValueOnce({ data: 'second coffee' })
    await press()
    expect(await press(coffee, new Map())).toBe('second coffee')
    expect(keys()[1]).not.toBe(keys()[0])
  })

  it.each([401, 403, 409, 429])('does not take a %s for an answer about an earlier try', async (status) => {
    post.mockRejectedValueOnce(failure()).mockRejectedValueOnce(failure(status)).mockResolvedValueOnce({ data: 'saved' })
    await press()
    expect(await press()).toMatchObject({ status, outcomeUnknown: true })
    await press()
    expect(new Set(keys()).size).toBe(1)
  })

  it('sends a double press once', async () => {
    post.mockResolvedValue({ data: 'saved' })
    await Promise.all([press(), press()])
    expect(post).toHaveBeenCalledTimes(1)
  })

  it.each([
    ['after a success', () => post.mockResolvedValueOnce({ data: 'saved' })],
    ['after the server rejected the request', () => post.mockRejectedValueOnce(failure(400))],
    ['after a conflict on the first try', () => post.mockRejectedValueOnce(failure(409))],
  ])('uses a new key %s', async (_name, arrange) => {
    arrange()
    post.mockResolvedValueOnce({ data: 'saved' })
    await press()
    await press()
    expect(keys()[1]).not.toBe(keys()[0])
  })

  it('warns about a request left without an answer, until the answer arrives', async () => {
    let arrive = (_: unknown) => {}
    post.mockReturnValueOnce(new Promise((resolve) => (arrive = resolve)))
    const pending = press()
    leaveAttempts(form)
    expect(useUnresolvedRequests.getState().keys).toHaveLength(1)
    arrive({ data: 'saved' })
    await pending
    expect(useUnresolvedRequests.getState().keys).toHaveLength(0)
  })

  it('does not warn when everything was answered', async () => {
    post.mockRejectedValueOnce(failure(400))
    await press()
    leaveAttempts(form)
    expect(useUnresolvedRequests.getState().keys).toHaveLength(0)
  })
})
