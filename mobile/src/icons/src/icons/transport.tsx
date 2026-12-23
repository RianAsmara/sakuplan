import { Circle, Path, Rect } from "react-native-svg"
import { createIcon } from "../create-icon"

/** Transportasi */
export const TransportIcon = createIcon("TransportIcon", (t) => (
  <>
    <Rect x="4" y="3" width="16" height="15" rx="3" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
    <Path d="M4 11h16" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
    <Path d="M7.500 18v3" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
    <Path d="M16.500 18v3" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
    <Circle cx="8" cy="14.5" r="1.1" stroke="none" fill={t("line").color} fillOpacity={t("line").opacity} />
    <Circle cx="16" cy="14.5" r="1.1" stroke="none" fill={t("line").color} fillOpacity={t("line").opacity} />
  </>
))

export default TransportIcon
