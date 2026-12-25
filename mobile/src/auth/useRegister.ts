import { useMutation, useQueryClient } from '@tanstack/react-query'
import { api } from '../api/client'
import { ApiError, errorBody, statusFromError } from '../api/errors'
import { openSession } from './openSession'
import { CURRENT_PRIVACY_VERSION, CURRENT_TERMS_VERSION } from './consentVersions'
import type { components } from '../api/client'

interface RegisterInput {
  email: string
  password: string
  displayName: string
}

export function useRegister() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: async (input: RegisterInput) => {
      try {
        const { data } = await api.post<components['schemas']['TokenPair']>('/v1/auth/register', {
          email: input.email,
          password: input.password,
          display_name: input.displayName,
          accepted_terms_version: CURRENT_TERMS_VERSION,
          accepted_privacy_version: CURRENT_PRIVACY_VERSION,
        })
        return data
      } catch (error) {
        throw new ApiError('registration_failed', statusFromError(error), errorBody(error))
      }
    },
    onSuccess: (data) => openSession(queryClient, data),
  })
}
