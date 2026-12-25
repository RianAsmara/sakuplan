import { useQuery } from '@tanstack/react-query'
import { api } from '../api/client'
import type { operations } from '../api/client'

type AccountsResponse = operations['listAccounts']['responses'][200]['content']['application/json']

const load = (url: string) => async () => {
  try {
    const { data } = await api.get<AccountsResponse>(url)
    return data.data
  } catch {
    throw new Error('failed_to_load_accounts')
  }
}

/** The accounts in use. */
export function useAccounts() {
  return useQuery({ queryKey: ['accounts'], queryFn: load('/v1/accounts') })
}

/** Deleted ones too: old transactions still name them, and they can be brought back. */
export function useAllAccounts() {
  return useQuery({
    queryKey: ['accounts', 'all'],
    queryFn: load('/v1/accounts?include_archived=true'),
  })
}
