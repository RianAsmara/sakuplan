import { Path } from "react-native-svg"
import { createIcon } from "../create-icon"

/** Notifikasi */
export const NotificationIcon = createIcon("NotificationIcon", (t) => (
  <>
    <Path d="M5 17.5c1.2-1.4 1.5-3 1.5-5.5V9.5a5.5 5.5 0 0 1 11 0V12c0 2.5.3 4.1 1.5 5.5z" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
    <Path d="M10.5 21h3" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
  </>
))

export default NotificationIcon
