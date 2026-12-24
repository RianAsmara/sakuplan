import { useSyncExternalStore } from 'react'
import { toDateOnly } from '../format/date'

let today = new Date()
const listeners = new Set<() => void>()

/** Moves `useToday` along. Returns true when the calendar day has changed. */
export function checkDay(): boolean {
  const now = new Date()
  if (toDateOnly(now) === toDateOnly(today)) return false
  today = now
  listeners.forEach((notify) => notify())
  return true
}

function subscribe(listener: () => void) {
  listeners.add(listener)
  return () => {
    listeners.delete(listener)
  }
}

/** The current calendar day. A screen left open re-renders when the day changes; ignore the time. */
export function useToday(): Date {
  return useSyncExternalStore(subscribe, () => today)
}
