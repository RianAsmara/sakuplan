import { Circle, Rect } from "react-native-svg"
import { createIcon } from "../create-icon"

/** Gaji */
export const SalaryIcon = createIcon("SalaryIcon", (t) => (
  <>
    <Rect x="3" y="6" width="18" height="12" rx="2" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
    <Circle cx="12" cy="12" r="2.5" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
    <Circle cx="6.8" cy="12" r="1.1" stroke="none" fill={t("line").color} fillOpacity={t("line").opacity} />
    <Circle cx="17.2" cy="12" r="1.1" stroke="none" fill={t("line").color} fillOpacity={t("line").opacity} />
  </>
))

export default SalaryIcon
