import { Path } from "react-native-svg"
import { createIcon } from "../create-icon"

/** Anggaran */
export const BudgetIcon = createIcon("BudgetIcon", (t) => (
  <>
    <Path d="M5 3h14a1 1 0 0 1 1 1v11.500a2 2 0 0 1-1 1.700l-6 3.500a2 2 0 0 1-2 0l-6-3.500a2 2 0 0 1-1-1.700V4a1 1 0 0 1 1-1z" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
    <Path d="M4 8.500h16" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
  </>
))

export default BudgetIcon
