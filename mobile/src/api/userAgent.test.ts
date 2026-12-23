import { androidDeviceLabel, buildUserAgent } from './userAgent'

describe('buildUserAgent', () => {
  it('describes the app, the system and the device', () => {
    expect(
      buildUserAgent({ appVersion: '1.0.0', system: 'Android 16', device: 'Samsung SM-S921B' }),
    ).toBe('SakuPlan/1.0.0 (Android 16; Samsung SM-S921B)')
  })

  it('drops characters that are illegal in a header or used as separators', () => {
    expect(
      buildUserAgent({ appVersion: '1.0.0', system: 'Android 16', device: 'Télé (2);\nX' }),
    ).toBe('SakuPlan/1.0.0 (Android 16; Tl 2 X)')
  })

  it('omits the parentheses when nothing is known about the device', () => {
    expect(buildUserAgent({ appVersion: '1.0.0', system: '', device: '' })).toBe('SakuPlan/1.0.0')
  })
})

describe('androidDeviceLabel', () => {
  it('capitalizes and prefixes the manufacturer', () => {
    expect(androidDeviceLabel('samsung', 'SM-S921B')).toBe('Samsung SM-S921B')
  })

  it('does not repeat a manufacturer the model already names', () => {
    expect(androidDeviceLabel('OnePlus', 'ONEPLUS A6003')).toBe('ONEPLUS A6003')
  })
})
