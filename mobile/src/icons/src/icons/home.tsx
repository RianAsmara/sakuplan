import { Path } from "react-native-svg"
import { createIcon } from "../create-icon"

/** Beranda */
export const HomeIcon = createIcon("HomeIcon", (t) => (
  <>
    <Path d="M3 11l7.9-7a1.7 1.7 0 0 1 2.2 0L21 11" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
    <Path d="M5.5 9.5V19a2 2 0 0 0 2 2h9a2 2 0 0 0 2-2V9.5" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
    <Path d="M12 21v-5" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
  </>
))

export default HomeIcon
