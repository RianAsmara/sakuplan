import { create } from 'zustand'
import { useAuthStore } from '../auth/store'

interface UnresolvedRequests {
  /** Idempotency keys of money requests whose form was left before the outcome was known. */
  keys: string[]
  /** The session they belong to; another user must not see the warning. */
  epoch: number
  add: (keys: string[]) => void
  resolve: (key: string) => void
  dismiss: () => void
}

/** In memory only: no part of a money request is written to disk. */
export const useUnresolvedRequests = create<UnresolvedRequests>((set) => ({
  keys: [],
  epoch: 0,
  add: (keys) =>
    set((state) => {
      const epoch = useAuthStore.getState().sessionEpoch
      const kept = state.epoch === epoch ? state.keys : []
      return { epoch, keys: [...new Set([...kept, ...keys])] }
    }),
  resolve: (key) => set((state) => ({ keys: state.keys.filter((other) => other !== key) })),
  dismiss: () => set({ keys: [] }),
}))
