import { Path } from "react-native-svg"
import { createIcon } from "../create-icon"

/** Kesehatan */
export const HealthIcon = createIcon("HealthIcon", (t) => (
  <>
    <Path d="M12 20.500C6 16.500 3 13 3 9a5 5 0 0 1 9-3 5 5 0 0 1 9 3c0 4-3 7.500-9 11.500z" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
    <Path d="M12 9.500v5" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
    <Path d="M9.500 12h5" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
  </>
))

export default HealthIcon
