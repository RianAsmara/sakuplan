import { Path, Rect } from "react-native-svg"
import { createIcon } from "../create-icon"

/** Akun & saldo */
export const AccountIcon = createIcon("AccountIcon", (t) => (
  <>
    <Rect x="3" y="5" width="18" height="14" rx="2" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
    <Path d="M3 10h18" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
    <Path d="M7 15h3" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
  </>
))

export default AccountIcon
