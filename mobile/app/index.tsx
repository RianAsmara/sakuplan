import { Redirect } from 'expo-router'
import { useAuthStore } from '../src/auth/store'

/** The root layout renders this only once the session is known. */
export default function Index() {
  const accessToken = useAuthStore((state) => state.accessToken)
  return <Redirect href={accessToken ? '/(app)/(tabs)/home' : '/(auth)/login'} />
}
