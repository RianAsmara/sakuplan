import { api } from '../api/client'
import { useSave } from '../api/useSave'
import type { components } from '../api/client'

type CreateAccountRequest = components['schemas']['CreateAccountRequest']
type Account = components['schemas']['Account']

export function useCreateAccount() {
  return useSave((input: CreateAccountRequest) => api.post<Account>('/v1/accounts', input))
}
