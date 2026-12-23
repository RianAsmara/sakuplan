import { flattenNotifications, replaceNotification } from './notificationPages'
import type { Notification } from './notificationPages'

const item = (id: string, read_at: string | null = null): Notification => ({
  id,
  type: 'bill_reminder',
  message: `Pesan ${id}`,
  read_at,
  created_at: '2026-12-24T00:00:00Z',
})

const pages = (...groups: Notification[][]) => ({
  pages: groups.map((data) => ({ data, meta: { unread_count: 0 } })),
  pageParams: groups.map(() => undefined),
})

describe('flattenNotifications', () => {
  it('joins pages in order and drops repeats', () => {
    const flat = flattenNotifications(pages([item('c'), item('b')], [item('b'), item('a')]))
    expect(flat.map((n) => n.id)).toEqual(['c', 'b', 'a'])
  })

  it('is empty before the first page loads', () => {
    expect(flattenNotifications(undefined)).toEqual([])
  })
})

describe('replaceNotification', () => {
  it('updates only the matching notification', () => {
    const before = pages([item('b')], [item('a')])
    const after = replaceNotification(before, item('a', '2026-12-24T01:00:00Z'))
    expect(flattenNotifications(after).map((n) => n.read_at)).toEqual([
      null,
      '2026-12-24T01:00:00Z',
    ])
    expect(flattenNotifications(before)[1].read_at).toBeNull()
  })

  it('leaves an empty cache alone', () => {
    expect(replaceNotification(undefined, item('a'))).toBeUndefined()
  })
})
