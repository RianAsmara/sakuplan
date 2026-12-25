import { REQUEST_TIMEOUT_MS, resolveBaseUrl } from './baseUrl'
import { api } from './client'

const LOCAL = 'http://localhost:8080'

it('uses the configured address, without a slash at the end', () => {
  expect(resolveBaseUrl(' https://api.example.com/ ', LOCAL, false)).toBe('https://api.example.com')
})

it('falls back to this computer in development only', () => {
  expect(resolveBaseUrl(undefined, LOCAL, true)).toBe(LOCAL)
  expect(() => resolveBaseUrl('', LOCAL, false)).toThrow('EXPO_PUBLIC_API_URL')
})

it('gives every request a time limit', () => {
  expect(REQUEST_TIMEOUT_MS).toBe(30_000)
  expect(api.defaults.timeout).toBe(REQUEST_TIMEOUT_MS)
})
