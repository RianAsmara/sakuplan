import { Circle } from "react-native-svg"
import { createIcon } from "../create-icon"

/** Lainnya */
export const MoreIcon = createIcon("MoreIcon", (t) => (
  <>
    <Circle cx="5" cy="12" r="1.8" stroke="none" fill={t("line").color} fillOpacity={t("line").opacity} />
    <Circle cx="12" cy="12" r="1.8" stroke="none" fill={t("line").color} fillOpacity={t("line").opacity} />
    <Circle cx="19" cy="12" r="1.8" stroke="none" fill={t("line").color} fillOpacity={t("line").opacity} />
  </>
))

export default MoreIcon
