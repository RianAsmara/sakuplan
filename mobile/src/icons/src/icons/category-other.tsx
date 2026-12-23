import { Circle, Path } from "react-native-svg"
import { createIcon } from "../create-icon"

/** Kategori lain */
export const CategoryOtherIcon = createIcon("CategoryOtherIcon", (t) => (
  <>
    <Path d="M3.500 4.500a1 1 0 0 1 1-1H11a2 2 0 0 1 1.400.6l7.500 7.500a2 2 0 0 1 0 2.800l-5.500 5.500a2 2 0 0 1-2.800 0l-7.500-7.500a2 2 0 0 1-.6-1.400z" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
    <Circle cx="8.2" cy="8.2" r="1.4" stroke="none" fill={t("line").color} fillOpacity={t("line").opacity} />
  </>
))

export default CategoryOtherIcon
