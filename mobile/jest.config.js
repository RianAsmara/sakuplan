module.exports = {
  preset: 'jest-expo',
  // Render tests are slow when the machine is busy.
  testTimeout: 30_000,
  setupFilesAfterEnv: ['<rootDir>/jest.setup.js'],
  transformIgnorePatterns: [
    'node_modules/(?!(.*react-native.*|expo.*|@expo.*|tamagui|@tamagui|@react-navigation|test-renderer)(/|$))',
  ],
}
