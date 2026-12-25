// The library is native code only; googleSignIn.test.tsx brings its own.
module.exports = {
  GoogleOneTapSignIn: { configure: jest.fn(), checkPlayServices: jest.fn(), presentExplicitSignIn: jest.fn(), signOut: jest.fn() },
}
