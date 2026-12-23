import { Path } from "react-native-svg"
import { createIcon } from "../create-icon"

/** Transaksi */
export const TransactionsIcon = createIcon("TransactionsIcon", (t) => (
  <>
    <Path d="M7.5 20V5" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
    <Path d="M4 8.5L7.5 5l3.5 3.5" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
    <Path d="M16.5 4v15" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
    <Path d="M13 15.5l3.5 3.5 3.5-3.5" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
  </>
))

export default TransactionsIcon
