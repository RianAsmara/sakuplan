import { Circle, Path } from "react-native-svg"
import { createIcon } from "../create-icon"

/** Rekomendasi AI */
export const AiSuggestionIcon = createIcon("AiSuggestionIcon", (t) => (
  <>
    <Path d="M10.5 3.5c.9 4.8 2.2 6.1 7 7-4.8.9-6.1 2.2-7 7-.9-4.8-2.2-6.1-7-7 4.8-.9 6.1-2.2 7-7z" fill="none" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" stroke={t("line").color} strokeOpacity={t("line").opacity} />
    <Circle cx="18.5" cy="18.5" r="1.8" stroke="none" fill={t("line").color} fillOpacity={t("line").opacity} />
  </>
))

export default AiSuggestionIcon
