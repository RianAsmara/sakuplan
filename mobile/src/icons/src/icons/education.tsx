import { Path } from "react-native-svg"
import { createIcon } from "../create-icon"

/** Pendidikan */
export const EducationIcon = createIcon("EducationIcon", (t) => (
  <>
    <Path d="M12 6.500C10 5 7 4.500 3 4.500V18c4 0 7 .5 9 2 2-1.500 5-2 9-2V4.500c-4 0-7 .5-9 2z" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
    <Path d="M12 6.500v14" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
  </>
))

export default EducationIcon
