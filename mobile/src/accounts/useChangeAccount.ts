import { api } from '../api/client'
import { useSave } from '../api/useSave'
import type { components } from '../api/client'

type Schemas = components['schemas']
type Account = Schemas['Account']

// The server accepts a repeat of each of these without doing anything twice.

export function useUpdateAccount(id: string) {
  return useSave((input: Schemas['UpdateAccountRequest']) => api.put<Account>(`/v1/accounts/${id}`, input))
}

export function useDeleteAccount(id: string) {
  return useSave((input: Schemas['ArchiveAccountRequest']) =>
    api.post<Account>(`/v1/accounts/${id}/archive`, input),
  )
}

export function useRestoreAccount() {
  return useSave((id: string) => api.post<Account>(`/v1/accounts/${id}/restore`))
}
