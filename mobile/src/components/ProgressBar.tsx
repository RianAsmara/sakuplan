import { View } from 'tamagui'

/** `pct` is 0 to 100; anything outside is clamped. */
export function ProgressBar({ pct, fill }: { pct: number; fill: string }) {
  const width = Math.min(Math.max(pct, 0), 100)
  return (
    <View height={8} borderRadius={4} backgroundColor="$tekan" overflow="hidden" alignSelf="stretch">
      <View width={`${width}%`} height="100%" borderRadius={4} backgroundColor={fill} />
    </View>
  )
}
