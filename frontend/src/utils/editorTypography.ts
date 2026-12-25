export const defaultFontFamily =
  'SFMono-Regular, Consolas, Liberation Mono, Menlo, Courier, monospace'

const genericFontFamilies = new Set([
  'serif',
  'sans-serif',
  'monospace',
  'cursive',
  'fantasy',
  'system-ui',
  'ui-serif',
  'ui-sans-serif',
  'ui-monospace',
  'ui-rounded',
  'emoji',
  'math',
  'fangsong',
])

type FontName = { name: string; generic: boolean }

function parseFontFamilies(value: unknown): FontName[] | null {
  if (typeof value !== 'string' || value.length > 256 || /\p{Cc}/u.test(value))
    return null
  const list = value.trim()
  if (!list) return []
  const token = /\s*(?:"([^"]+)"|'([^']+)'|([^,\s][^,]*?))\s*(,|$)/gy
  const names: FontName[] = []
  while (token.lastIndex < list.length) {
    const match = token.exec(list)
    if (!match || (match[4] && token.lastIndex === list.length)) return null
    const name = (match[1] ?? match[2] ?? match[3]).trim()
    if (!name || (match[3] && /^["']/.test(name))) return null
    names.push({
      name,
      generic: Boolean(match[3]) && genericFontFamilies.has(name.toLowerCase()),
    })
  }
  return names
}

export function isValidFontFamily(value: unknown) {
  const names = parseFontFamilies(value)
  return names !== null && names.length > 0
}

export function editorFontFamilyCss(value: unknown) {
  const names = parseFontFamilies(value)
  return (
    names
      ?.map(({ name, generic }) =>
        generic ? name.toLowerCase() : JSON.stringify(name),
      )
      .join(', ') || ''
  )
}
