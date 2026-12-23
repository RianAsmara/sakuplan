import { Path } from "react-native-svg"
import { createIcon } from "../create-icon"

/** Makanan dan Minuman */
export const FoodIcon = createIcon("FoodIcon", (t) => (
  <>
    <Path d="M3 11h18a9 9 0 0 1-5 8v2H8v-2a9 9 0 0 1-5-8z" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
    <Path d="M9 7c0-1.500 1.500-1.500 1.500-3.500" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
    <Path d="M14 7c0-1.500 1.500-1.500 1.500-3.500" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
  </>
))

export default FoodIcon
