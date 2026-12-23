import { Path } from "react-native-svg"
import { createIcon } from "../create-icon"

/** Target tabungan */
export const GoalIcon = createIcon("GoalIcon", (t) => (
  <>
    <Path d="M6 21V4" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
    <Path d="M6 4h12.5l-3 4.5 3 4.5H6" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
  </>
))

export default GoalIcon
