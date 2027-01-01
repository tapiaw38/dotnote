import { useNoteList } from './useNoteList'
import { useLibrary } from './useLibrary'
import type { NotebookRow } from '../types/library'
import { computed, type Ref, reactive } from 'vue'
import type { Notebook } from '../types/library'

export function useNotebookTree(
  filter: Ref<string>,
  byCount: () => boolean = () => false,
) {
  const store = reactive({ ...useNoteList(), ...useLibrary() })

  const rows = computed<NotebookRow[]>(() => {
    const query = filter.value.trim().toLocaleLowerCase()
    const books = store.notebooks.filter(
      (book) => !store.workspaceIds || store.workspaceIds.has(book.id),
    )
    const isRoot = (book: Notebook) => book.id === store.workspaceId
    const byId = new Map(books.map((book) => [book.id, book]))
    const visible = new Set<string>()
    if (query) {
      for (const match of books) {
        if (!match.name.toLocaleLowerCase().includes(query)) continue
        for (
          let book: Notebook | undefined = match;
          book && !visible.has(book.id);
          book = book.parentId ? byId.get(book.parentId) : undefined
        ) {
          visible.add(book.id)
        }
      }
    }
    const children = new Map<string | null, Notebook[]>()
    for (const book of books) {
      if (query && !visible.has(book.id)) continue
      const parent = isRoot(book) ? null : book.parentId
      children.set(parent, [...(children.get(parent) ?? []), book])
    }
    for (const list of children.values()) {
      list.sort((a, b) => {
        if (byCount()) {
          const counts = store.notebookCounts
          const more = (counts.get(b.id) ?? 0) - (counts.get(a.id) ?? 0)
          if (more) return more
        }
        if (a.order != null && b.order != null && a.order !== b.order)
          return a.order - b.order
        if (a.order != null && b.order == null) return -1
        if (a.order == null && b.order != null) return 1
        return a.name.localeCompare(b.name)
      })
    }
    const result: NotebookRow[] = []
    const walk = (parent: string | null, depth: number) => {
      for (const book of children.get(parent) ?? []) {
        const nested = !isRoot(book) && (children.get(book.id) ?? []).length > 0
        const collapsed =
          !query && !isRoot(book) && store.collapsed.includes(book.id)
        result.push({ book, depth, nested, collapsed })
        if (!collapsed) walk(book.id, depth + 1)
      }
    }
    walk(null, 0)
    return result
  })

  return { rows }
}
