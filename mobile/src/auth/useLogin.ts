import { useMutation, useQueryClient } from '@tanstack/react-query'
import { api } from '../api/client'
import { ApiError, errorBody, statusFromError } from '../api/errors'
import { openSession } from './openSession'
import type { components } from '../api/client'

interface LoginInput {
  email: string
  password: string
}

export function useLogin() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: async (input: LoginInput) => {
      try {
        const { data } = await api.post<components['schemas']['TokenPair']>('/v1/auth/login', input)
        return data
      } catch (error) {
        throw new ApiError('login_failed', statusFromError(error), errorBody(error))
      }
    },
    onSuccess: (data) => openSession(queryClient, data),
  })
}
