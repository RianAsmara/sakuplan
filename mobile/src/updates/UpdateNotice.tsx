import { useState } from 'react'
import * as Updates from 'expo-updates'
import { useUnresolvedRequests } from '../api/unresolvedRequests'
import { Notice } from '../components/FigureNotices'

/** Offers the restart into a downloaded version. */
export function UpdateNotice() {
  const { isUpdatePending } = Updates.useUpdates()
  // That warning is only in memory, so a restart would lose it.
  const unresolved = useUnresolvedRequests((state) => state.keys.length > 0)
  const [failed, setFailed] = useState(false)
  if (!isUpdatePending || unresolved) return null
  return (
    <Notice
      text={
        failed
          ? 'Versi baru belum bisa dibuka. Tutup aplikasi, lalu buka lagi.'
          : 'Versi baru SakuPlan sudah siap dipakai.'
      }
      action="Buka versi baru"
      onPress={() => {
        setFailed(false)
        Updates.reloadAsync().catch(() => setFailed(true))
      }}
    />
  )
}
