import type { Note, Notebook } from '../../types/library'

export const toNotebook = (book: {
  id: string
  name: string
  parentId?: string
  icon?: string
  order?: number
}): Notebook => ({
  id: book.id,
  name: book.name,
  parentId: book.parentId ?? null,
  ...(book.icon != null && { icon: book.icon }),
  ...(book.order != null && { order: book.order }),
})

export const toRaw = (note: Note) => ({
  ...note,
  notebookId: note.notebookId ?? undefined,
})
