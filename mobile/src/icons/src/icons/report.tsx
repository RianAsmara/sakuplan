import { Path } from "react-native-svg"
import { createIcon } from "../create-icon"

/** Laporan */
export const ReportIcon = createIcon("ReportIcon", (t) => (
  <>
    <Path d="M3.5 21h17" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
    <Path d="M7 16.5v-4" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
    <Path d="M12 16.5V4" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
    <Path d="M17 16.5V8" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
  </>
))

export default ReportIcon
