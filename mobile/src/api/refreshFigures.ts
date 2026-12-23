import type { QueryClient } from '@tanstack/react-query'

/**
 * Refetches everything on screen and marks the rest stale. A single transaction
 * changes balances, safe-to-spend, budgets, reports, goals and notifications, so
 * picking queries by hand leaves an old figure somewhere.
 */
export function refreshFigures(queryClient: QueryClient): Promise<void> {
  return queryClient.invalidateQueries()
}
