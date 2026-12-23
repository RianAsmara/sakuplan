export interface DeviceInfo {
  appVersion: string
  /** e.g. "Android 16" or "iOS 26.1" */
  system: string
  /** e.g. "Samsung SM-S921B" or "iPhone" */
  device: string
}

// Header values must stay printable ASCII, and `(`, `)` and `;` are the
// separators the session list parses back out.
function sanitize(value: string): string {
  return value
    .replace(/[^\x20-\x7e]/g, '')
    .replace(/[();]/g, ' ')
    .replace(/\s+/g, ' ')
    .trim()
}

/** "SakuPlan/1.0.0 (Android 16; Samsung SM-S921B)". Parsed by deviceNameFromUserAgent. */
export function buildUserAgent({ appVersion, system, device }: DeviceInfo): string {
  const details = [system, device].map(sanitize).filter(Boolean).join('; ')
  return `SakuPlan/${sanitize(appVersion)}${details ? ` (${details})` : ''}`
}

/** Prefixes the maker unless the model already starts with it ("Google" + "Pixel 9"). */
export function androidDeviceLabel(manufacturer: string, model: string): string {
  const maker = manufacturer.charAt(0).toUpperCase() + manufacturer.slice(1)
  if (model.toLowerCase().startsWith(manufacturer.toLowerCase())) return model
  return `${maker} ${model}`.trim()
}
