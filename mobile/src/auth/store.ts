import { create } from 'zustand'
import type { components } from '../api/client'

type User = components['schemas']['User']

interface AuthState {
  accessToken: string | null
  user: User | null
  isHydrating: boolean
  /**
   * Changes whenever a session ends or passes to another user. Async work that
   * started under one epoch must not touch the session of a later one.
   */
  sessionEpoch: number
  setSession: (accessToken: string, user: User) => void
  clearSession: () => void
  setHydrating: (value: boolean) => void
}

export const useAuthStore = create<AuthState>((set) => ({
  accessToken: null,
  user: null,
  isHydrating: true,
  sessionEpoch: 0,
  setSession: (accessToken, user) => 
    set((state) => ({
      accessToken,
      user,
      sessionEpoch:
        state.user && state.user.id !== user.id ? state.sessionEpoch + 1 : state.sessionEpoch,
    })),
  clearSession: () =>
    set((state) => ({ accessToken: null, user: null, sessionEpoch: state.sessionEpoch + 1 })),
  setHydrating: (value) => set({ isHydrating: value }),
}))
