// Tamagui's press animations keep running after an event; nothing in the tests depends on them.
const original = console.error
console.error = (...args) => {
  if (String(args[0]).includes('not wrapped in act') && args.some((arg) => String(arg).includes('Animated('))) return
  original(...args)
}
