import { NOTIFICATION_TYPES, notificationTypeLabel } from './preferenceLabels'

describe('notification preference labels', () => {
  it('covers the six types with distinct labels', () => {
    expect(NOTIFICATION_TYPES).toHaveLength(6)
    expect(new Set(NOTIFICATION_TYPES.map(notificationTypeLabel)).size).toBe(6)
  })

  it('labels a type in Indonesian', () => {
    expect(notificationTypeLabel('bill_reminder')).toBe('Pengingat tagihan')
  })
})
