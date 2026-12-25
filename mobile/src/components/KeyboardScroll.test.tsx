import { act, render, screen } from '@testing-library/react-native'
import { DeviceEventEmitter, Platform, StyleSheet, Text } from 'react-native'
import { TamaguiProvider } from 'tamagui'
import tamaguiConfig from '../../tamagui.config'
import { KeyboardScroll } from './KeyboardScroll'

type Node = { props: Record<string, any>; parent: Node | null }

// Android draws edge to edge and does not shrink the window for the keyboard.
it('makes room for the keyboard on Android', async () => {
  const os = jest.replaceProperty(Platform, 'OS', 'android')
  await render(
    <TamaguiProvider config={tamaguiConfig} defaultTheme="light">
      <KeyboardScroll>
        <Text>Isian</Text>
      </KeyboardScroll>
    </TamaguiProvider>,
  )
  const body = () => {
    let node = screen.getByText('Isian') as unknown as Node | null
    while (node && !(node.props.onLayout && StyleSheet.flatten(node.props.style)?.flex === 1 && 'paddingBottom' in (StyleSheet.flatten(node.props.style) ?? {}))) node = node.parent
    return node
  }
  const before = body()
  expect(before).not.toBeNull()
  await act(async () => {
    before!.props.onLayout({ persist() {}, nativeEvent: { layout: { x: 0, y: 40, width: 400, height: 760 } } })
  })
  await act(async () => {
    DeviceEventEmitter.emit('keyboardDidShow', { duration: 0, easing: 'keyboard', endCoordinates: { screenX: 0, screenY: 500, width: 400, height: 300 } })
  })
  expect(StyleSheet.flatten(body()!.props.style).paddingBottom).toBe(300)
  os.restore()
})
