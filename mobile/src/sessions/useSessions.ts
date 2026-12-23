import { useQuery } from '@tanstack/react-query'
import { api } from '../api/client'
import type { operations } from '../api/client'

type SessionsResponse = operations['listSessions']['responses'][200]['content']['application/json']

export function useSessions() {
  return useQuery({
    queryKey: ['sessions'],
    queryFn: async () => {
      try {
        const { data } = await api.get<SessionsResponse>('/v1/sessions')
        return data.data
      } catch {
        throw new Error('failed_to_load_sessions')
      }
    },
  })
}
