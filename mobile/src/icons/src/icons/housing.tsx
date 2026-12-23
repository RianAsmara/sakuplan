import { Circle, Path } from "react-native-svg"
import { createIcon } from "../create-icon"

/** Tempat Tinggal */
export const HousingIcon = createIcon("HousingIcon", (t) => (
  <>
    <Circle cx="8" cy="16" r="5" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
    <Path d="M11.600 12.400L20.500 3.500" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
    <Path d="M16.500 7.500l3 3" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
  </>
))

export default HousingIcon
