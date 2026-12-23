import { Circle, Path } from "react-native-svg"
import { createIcon } from "../create-icon"

/** Privasi & keamanan */
export const PrivacyIcon = createIcon("PrivacyIcon", (t) => (
  <>
    <Path d="M12 3l7.5 2.7V12c0 4.4-3 7.4-7.5 9-4.5-1.6-7.5-4.6-7.5-9V5.7z" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
    <Circle cx="12" cy="10.5" r="1.6" stroke="none" fill={t("line").color} fillOpacity={t("line").opacity} />
    <Path d="M12 11.5V15" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
  </>
))

export default PrivacyIcon
