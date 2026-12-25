import type { ReactNode } from 'react'
import { act, render, screen } from '@testing-library/react-native'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { AxiosError } from 'axios'
import { TamaguiProvider } from 'tamagui'
import tamaguiConfig from '../../tamagui.config'

/** Waits for the mocked requests and the renders that follow them. */
export const settle = () =>
  act(async () => {
    await new Promise((resolve) => setTimeout(resolve, 50))
  })

export async function renderScreen(children: ReactNode): Promise<QueryClient> {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false, gcTime: Infinity }, mutations: { gcTime: Infinity } } })
  await render(
    <TamaguiProvider config={tamaguiConfig} defaultTheme="light">
      <QueryClientProvider client={client}>{children}</QueryClientProvider>
    </TamaguiProvider>,
  )
  await settle()
  return client
}

/** Every text on screen, in reading order. */
export function texts(): string[] {
  const out: string[] = []
  const walk = (node: unknown) => {
    if (typeof node === 'string') out.push(node)
    else if (Array.isArray(node)) node.forEach(walk)
    else if (node) walk((node as { children?: unknown }).children)
  }
  walk(screen.toJSON())
  return out
}

/** The text right after `label`: the figure of a row. */
export function valueOf(label: string): string | undefined {
  const shown = texts()
  const index = shown.indexOf(label)
  return index < 0 ? undefined : shown[index + 1]
}

/** What axios throws for a status, or for a lost connection without one. */
export const failure = (status?: number) =>
  new AxiosError('failed', undefined, undefined, undefined, status ? ({ status } as never) : undefined)

/** A `get` that answers from `routes`; an Error is thrown, and an unknown URL is a lost connection. */
export function answer(routes: Record<string, unknown>) {
  return async (url: string) => {
    const data = routes[url]
    if (data === undefined) throw failure()
    if (data instanceof Error) throw data
    return { data }
  }
}

/**
 * Touches a text the way a phone does: the innermost element that claims the
 * touch gets it, and nothing around that hears of it. fireEvent.press climbs up
 * until something listens, so it does not notice a text that swallows a touch.
 */
export async function touch(text: string) {
  let node = screen.getAllByText(text)[0] as ReturnType<typeof screen.getByText> | null
  while (node && !node.props.onStartShouldSetResponder?.({})) node = node.parent
  if (!node) throw new Error(`nothing takes a touch on "${text}"`)
  const { onResponderGrant, onResponderRelease } = node.props
  await act(async () => {
    const event = { nativeEvent: {}, persist: () => undefined }
    onResponderGrant?.(event)
    onResponderRelease?.(event)
  })
  await settle()
}
