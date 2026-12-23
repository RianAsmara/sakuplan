import { Path } from "react-native-svg"
import { createIcon } from "../create-icon"

/** Hiburan */
export const EntertainmentIcon = createIcon("EntertainmentIcon", (t) => (
  <>
    <Path d="M4 5h16a1 1 0 0 1 1 1v3.500a2.500 2.500 0 0 0 0 5V18a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1v-3.500a2.500 2.500 0 0 0 0-5V6a1 1 0 0 1 1-1z" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
    <Path d="M14 9v1" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
    <Path d="M14 14v1" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
  </>
))

export default EntertainmentIcon
