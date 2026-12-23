// "SakuPlan/1.0.0 (Android 16; Samsung SM-S921B)", see buildUserAgent.
const APP_AGENT = /^SakuPlan\/\S+ \(([^;)]+)(?:; ([^)]+))?\)/

// Order matters: Edge and Opera also claim to be Chrome, and Chrome claims to be Safari.
const BROWSERS: [RegExp, string][] = [
  [/Edg(e|A|iOS)?\//, 'Edge'],
  [/OPR\//, 'Opera'],
  [/(Firefox|FxiOS)\//, 'Firefox'],
  [/(Chrome|CriOS)\//, 'Chrome'],
  [/Safari\//, 'Safari'],
]

// Android agents also say "Linux", and iPhone agents say "like Mac OS X".
const SYSTEMS: [RegExp, string][] = [
  [/Android/, 'Android'],
  [/iPhone/, 'iPhone'],
  [/iPad/, 'iPad'],
  [/Windows/, 'Windows'],
  [/Mac OS X/, 'macOS'],
  [/Linux/, 'Linux'],
]

function firstMatch(table: [RegExp, string][], userAgent: string): string | undefined {
  return table.find(([pattern]) => pattern.test(userAgent))?.[1]
}

/** Readable device name for the session list, from the stored User-Agent. */
export function deviceNameFromUserAgent(userAgent: string): string {
  const agent = userAgent.trim()

  const app = APP_AGENT.exec(agent)
  if (app) return app[2] ? `${app[2]}, ${app[1]}` : app[1]

  // Sessions opened before the app sent its own header carry the HTTP library's name.
  if (/^okhttp\//i.test(agent)) return 'Aplikasi Android'
  if (/CFNetwork\//.test(agent)) return 'Aplikasi iOS'

  const parts = [firstMatch(BROWSERS, agent), firstMatch(SYSTEMS, agent)].filter(Boolean)
  return parts.length > 0 ? parts.join(', ') : 'Perangkat tidak dikenal'
}
