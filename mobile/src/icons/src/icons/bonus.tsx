import { Path, Rect } from "react-native-svg"
import { createIcon } from "../create-icon"

/** Bonus */
export const BonusIcon = createIcon("BonusIcon", (t) => (
  <>
    <Rect x="3" y="8" width="18" height="4.5" rx="1" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
    <Path d="M5 12.500V19a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2v-6.500" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
    <Path d="M12 8v13" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
    <Path d="M12 8C9 8 7 6.800 7 5a2 2 0 0 1 2-2c1.800 0 3 2 3 5 0-3 1.200-5 3-5a2 2 0 0 1 2 2c0 1.800-2 3-5 3z" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
  </>
))

export default BonusIcon
