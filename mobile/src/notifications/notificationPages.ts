import type { InfiniteData } from '@tanstack/react-query'
import type { components, operations } from '../api/client'

export type Notification = components['schemas']['Notification']
export type NotificationsPage =
  operations['listNotifications']['responses'][200]['content']['application/json']
type Pages = InfiniteData<NotificationsPage, unknown>

/**
 * All loaded notifications, newest first. One that arrives between two page
 * requests can push an item onto the next page too, so repeats are dropped.
 */
export function flattenNotifications(data: Pages | undefined): Notification[] {
  const byId = new Map<string, Notification>()
  for (const page of data?.pages ?? []) {
    for (const item of page.data) if (!byId.has(item.id)) byId.set(item.id, item)
  }
  return [...byId.values()]
}

/** Swaps in the updated notification without refetching every loaded page. */
export function replaceNotification(
  data: Pages | undefined,
  updated: Notification,
): Pages | undefined {
  if (!data) return data
  return {
    ...data,
    pages: data.pages.map((page) => ({
      ...page,
      data: page.data.map((item) => (item.id === updated.id ? updated : item)),
    })),
  }
}
