import { api } from '../api/client'
import { useSave } from '../api/useSave'
import type { components } from '../api/client'

type SafeToSpend = components['schemas']['SafeToSpend']

const URL = '/v1/planning/buffer-release'

/** `true` releases the buffer until payday, `false` protects it again. Repeating either is harmless. */
export function useBufferRelease() {
  return useSave((released: boolean) =>
    released ? api.post<SafeToSpend>(URL) : api.delete<SafeToSpend>(URL),
  )
}
