import {
  BillIcon,
  BonusIcon,
  CategoryOtherIcon,
  EducationIcon,
  EntertainmentIcon,
  FoodIcon,
  HealthIcon,
  HousingIcon,
  SalaryIcon,
  TransportIcon,
} from '../icons/src'

// Keys are the `icon` values the API seeds for default categories.
const ICONS = {
  wallet: SalaryIcon,
  gift: BonusIcon,
  utensils: FoodIcon,
  car: TransportIcon,
  receipt: BillIcon,
  home: HousingIcon,
  heart: HealthIcon,
  book: EducationIcon,
  gamepad: EntertainmentIcon,
}

/** Decorative: always shown next to the category name. */
export function CategoryIcon({ icon, size = 18 }: { icon?: string; size?: number }) {
  const Icon = ICONS[icon as keyof typeof ICONS] ?? CategoryOtherIcon
  return <Icon size={size} />
}
