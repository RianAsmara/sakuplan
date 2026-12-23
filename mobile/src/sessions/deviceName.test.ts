import { buildUserAgent } from '../api/userAgent'
import { deviceNameFromUserAgent } from './deviceName'

describe('deviceNameFromUserAgent', () => {
  it.each([
    ['SakuPlan/1.0.0 (Android 16; Samsung SM-S921B)', 'Samsung SM-S921B, Android 16'],
    ['SakuPlan/1.0.0 (iOS 26.1; iPhone)', 'iPhone, iOS 26.1'],
    ['SakuPlan/1.0.0 (Android 16)', 'Android 16'],
    ['okhttp/4.12.0', 'Aplikasi Android'],
    ['mobile/1 CFNetwork/3826.500.111 Darwin/25.0.0', 'Aplikasi iOS'],
    [
      'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0.0.0 Safari/537.36',
      'Chrome, Windows',
    ],
    [
      'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0.0.0 Safari/537.36 Edg/140.0.0.0',
      'Edge, Windows',
    ],
    [
      'Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Mobile/15E148 Safari/604.1',
      'Safari, iPhone',
    ],
    [
      'Mozilla/5.0 (Linux; Android 15; Pixel 9) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0.0.0 Mobile Safari/537.36',
      'Chrome, Android',
    ],
    ['', 'Perangkat tidak dikenal'],
    ['curl/8.5.0', 'Perangkat tidak dikenal'],
  ])('reads %p as %p', (userAgent, expected) => {
    expect(deviceNameFromUserAgent(userAgent)).toBe(expected)
  })

  it('reads back what the app sends', () => {
    const agent = buildUserAgent({ appVersion: '1.0.0', system: 'Android 16', device: 'Google Pixel 9' })
    expect(deviceNameFromUserAgent(agent)).toBe('Google Pixel 9, Android 16')
  })
})
