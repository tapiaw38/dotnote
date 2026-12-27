import type { IconCatalog } from '../types/icons'

const prefix = 'lucide:'

export const lucideName = (icon: string | undefined) =>
  icon?.startsWith(prefix) ? icon.slice(prefix.length) : null

export const lucideValue = (name: string) => `${prefix}${name}`

export function iconBody(catalog: IconCatalog | null, name: string) {
  return catalog && Object.hasOwn(catalog.bodies, name)
    ? catalog.bodies[name]
    : null
}

export function searchIcons(catalog: IconCatalog, query: string) {
  const words = query
    .toLowerCase()
    .split(/[\s-]+/)
    .filter(Boolean)
  if (!words.length) return catalog.names
  const starts = words.join('-')
  const rank = (name: string) =>
    name === starts ? 0 : name.startsWith(starts) ? 1 : 2
  return catalog.names
    .filter((name) =>
      words.every((word) => catalog.keywords[name].includes(word)),
    )
    .sort((a, b) => rank(a) - rank(b))
}
