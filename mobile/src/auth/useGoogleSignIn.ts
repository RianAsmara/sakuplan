import { useState } from 'react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { api } from '../api/client'
import type { components } from '../api/client'
import { ApiError, errorBody, statusFromError } from '../api/errors'
import { CURRENT_PRIVACY_VERSION, CURRENT_TERMS_VERSION } from './consentVersions'
import { chooseGoogleAccount, type GoogleAccount } from './google'
import { openSession } from './openSession'

type Extra = Omit<components['schemas']['GoogleSignInRequest'], 'id_token'>
/** The one thing the server still needs before it lets this account in. */
export type GoogleStep = GoogleAccount & { need: 'password' | 'consent' }

const NEEDS: Record<string, GoogleStep['need']> = { GOOGLE_LINK_REQUIRED: 'password', GOOGLE_CONSENT_REQUIRED: 'consent' }

export function useGoogleSignIn() {
  const queryClient = useQueryClient()
  const [step, setStep] = useState<GoogleStep | null>(null)

  async function send(account: GoogleAccount, extra: Extra = {}) {
    const body: components['schemas']['GoogleSignInRequest'] = { id_token: account.idToken, ...extra }
    try {
      const { data } = await api.post<components['schemas']['TokenPair']>('/v1/auth/google', body)
      await openSession(queryClient, data)
    } catch (cause) {
      const error = new ApiError('google_sign_in_failed', statusFromError(cause), errorBody(cause))
      const need = NEEDS[error.code ?? '']
      if (need) return setStep({ ...account, need })
      // The token is spent or too old: only a new choice helps.
      if (error.code === 'GOOGLE_TOKEN_INVALID') setStep(null)
      throw error
    }
  }

  const choose = useMutation({
    mutationFn: async () => {
      const account = await chooseGoogleAccount()
      if (account) await send(account)
    },
  })
  const finish = useMutation({
    mutationFn: async (password?: string) => {
      if (!step) return
      await send(
        step,
        step.need === 'password' ? { password } : { accepted_terms_version: CURRENT_TERMS_VERSION, accepted_privacy_version: CURRENT_PRIVACY_VERSION },
      )
    },
  })

  return {
    step,
    pending: choose.isPending || finish.isPending,
    error: finish.error ?? choose.error,
    choose: () => {
      finish.reset()
      choose.mutate()
    },
    finish: (password?: string) => finish.mutate(password),
    cancel: () => {
      setStep(null)
      choose.reset()
      finish.reset()
    },
  }
}
