import { Circle, Path } from "react-native-svg"
import { createIcon } from "../create-icon"

/** Profil & preferensi */
export const ProfileIcon = createIcon("ProfileIcon", (t) => (
  <>
    <Circle cx="12" cy="7.5" r="4" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
    <Path d="M4.5 21a7.5 6 0 0 1 15 0" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
  </>
))

export default ProfileIcon
