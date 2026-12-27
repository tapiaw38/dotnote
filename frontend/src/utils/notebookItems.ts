import type { DnMenuItem } from '../components/common/DnMenu.types'
import type { Notebook } from '../types/library'
import { lucideName } from './notebookIcons'

export const notebookLabel = ({ icon, name }: Notebook) =>
  icon && lucideName(icon) === null ? `${icon} ${name}` : name

type Options = {
  root?: string
  exclude?: Set<string>
}

export function notebookMenuItems(
  notebooks: Notebook[],
  { root, exclude }: Options = {},
): DnMenuItem[] {
  const known = new Set(notebooks.map((book) => book.id))
  const children = new Map<string | null, Notebook[]>()
  for (const book of notebooks) {
    const parent =
      book.parentId && known.has(book.parentId) ? book.parentId : null
    children.set(parent, [...(children.get(parent) ?? []), book])
  }
  for (const list of children.values()) {
    list.sort(
      (a, b) =>
        (a.order ?? Infinity) - (b.order ?? Infinity) ||
        a.name.localeCompare(b.name),
    )
  }

  const items: DnMenuItem[] =
    root === undefined ? [] : [{ value: '', label: root }]
  const seen = new Set<string>()
  const walk = (parent: string | null, names: string[]) => {
    for (const book of children.get(parent) ?? []) {
      if (seen.has(book.id)) continue
      seen.add(book.id)
      const path = [...names, book.name]
      if (!exclude?.has(book.id)) {
        items.push({
          value: book.id,
          label: notebookLabel(book),
          ...(lucideName(book.icon) !== null && { icon: book.icon }),
          path: path.join(' › '),
          level: names.length,
        })
      }
      walk(book.id, path)
    }
  }
  walk(null, [])
  return items
}
