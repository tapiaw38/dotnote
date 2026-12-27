import set from '@iconify-json/lucide/icons.json'
import notice from '../../assets/icons/lucide/LICENSE?raw'
import type { IconCatalog } from '../../types/icons'

type IconEntry = { body: string; hidden?: boolean }

const icons: Record<string, IconEntry> = set.icons
const aliases: Record<string, { parent: string }> = set.aliases

const names = Object.keys(icons)
  .filter((name) => !icons[name].hidden)
  .sort()
const keywords: Record<string, string> = Object.fromEntries(
  names.map((name) => [name, name]),
)
const bodies: Record<string, string> = Object.fromEntries(
  Object.entries(icons).map(([name, icon]) => [name, icon.body]),
)

for (const [alias, { parent }] of Object.entries(aliases)) {
  if (!Object.hasOwn(icons, parent)) continue
  bodies[alias] = icons[parent].body
  if (Object.hasOwn(keywords, parent)) keywords[parent] += ` ${alias}`
}

export const catalog: IconCatalog = { notice, names, keywords, bodies }
