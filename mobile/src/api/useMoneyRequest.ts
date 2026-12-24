import { useEffect, useState } from 'react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import type { ApiError } from './errors'
import { leaveAttempts, postOnce, type Attempts } from './postOnce'
import { refreshFigures } from './refreshFigures'

interface MoneyRequest {
  url: string
  body: unknown
  /** Needed when one form can send different requests to the same `url`. */
  identity?: string
}

/**
 * A mutation that moves money. While `unclear` is set, the outcome of that input
 * is unknown: show only `retry` and a way out, so that nothing else can be
 * entered or changed. The component that calls this is the open form.
 */
export function useMoneyRequest<TResult, TInput>(
  toRequest: (input: TInput) => MoneyRequest,
  {
    attempts: shared,
    onMaybeSaved,
  }: {
    /** When the same request can be sent from more than one screen. */
    attempts?: Attempts
    onMaybeSaved?: () => void
  } = {},
) {
  const queryClient = useQueryClient()
  const [own] = useState<Attempts>(() => new Map())
  const attempts = shared ?? own
  useEffect(() => () => leaveAttempts(attempts), [attempts])

  const [unclear, setUnclear] = useState<TInput | null>(null)
  const mutation = useMutation<TResult, ApiError, TInput>({
    mutationFn: (input) => {
      const { url, body, identity } = toRequest(input)
      return postOnce<TResult>(attempts, url, body, identity)
    },
    onSuccess: async () => {
      onMaybeSaved?.()
      await refreshFigures(queryClient)
      setUnclear(null)
    },
    onError: (error, input) => {
      setUnclear(error.outcomeUnknown ? input : null)
      if (error.outcomeUnknown) onMaybeSaved?.()
      // It may have been saved after all, or was refused because the screen is out of date.
      void refreshFigures(queryClient)
    },
  })

  return {
    ...mutation,
    unclear,
    retry: (options?: Parameters<typeof mutation.mutate>[1]) => {
      if (unclear !== null && !mutation.isPending) mutation.mutate(unclear, options)
    },
    /** The user has been told to check the history; stop offering the retry. */
    giveUp: () => {
      setUnclear(null)
      mutation.reset()
    },
  }
}
