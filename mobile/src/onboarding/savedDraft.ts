import * as SecureStore from 'expo-secure-store'
import { emptyDraft, type Draft } from './draft'

const KEY = 'sakuplan.onboardingDraft'
const VERSION = 1
/** Balances and dates typed longer ago say little about today. */
const KEEP_MS = 7 * 24 * 60 * 60 * 1000

export interface SavedDraft {
  draft: Draft
  step: number
  savedAt: Date
}

// Only the newest value matters, and a delete must not be overtaken by an older write.
let wanted: string | null | undefined
let writing: Promise<void> | undefined

async function write() {
  while (wanted !== undefined) {
    const value = wanted
    wanted = undefined
    try {
      if (value === null) await SecureStore.deleteItemAsync(KEY)
      else await SecureStore.setItemAsync(KEY, value)
    } catch {
      // The answers are still on screen. Without this copy they are only not there next time.
    }
  }
  writing = undefined
}

function put(value: string | null): Promise<void> {
  wanted = value
  writing ??= write()
  return writing
}

/** Keeps unfinished answers on this phone, encrypted, for the user who typed them. */
export const saveDraft = (userId: string, draft: Draft, step: number, now = new Date()) =>
  put(JSON.stringify({ version: VERSION, userId, draft, step, savedAt: now.toISOString() }))

export const clearDraft = () => put(null)

/** The unfinished answers of this user. Those of someone else, or old ones, are deleted. */
export async function loadDraft(userId: string, now = new Date()): Promise<SavedDraft | null> {
  await writing
  try {
    const text = await SecureStore.getItemAsync(KEY)
    if (!text) return null
    const saved = JSON.parse(text)
    const savedAt = new Date(saved.savedAt)
    const age = now.getTime() - savedAt.getTime()
    if (saved.version === VERSION && saved.userId === userId && age >= 0 && age < KEEP_MS) {
      const draft: Draft = { ...emptyDraft, ...saved.draft }
      // Whether the money is in may have changed overnight, so that is asked again.
      if (savedAt.toDateString() !== now.toDateString()) Object.assign(draft, { received: undefined, incomeOn: undefined, incomeOnText: '' })
      return { draft, step: saved.step, savedAt }
    }
  } catch {
    // Unreadable is as good as gone.
  }
  await clearDraft()
  return null
}
