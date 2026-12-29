import type { Note, Notebook } from '../types/library'

const optionalFlags = [
  'deletedAt',
  'pinned',
  'agentUnread',
  'conflictCopy',
  'published',
  'sourceTemplateId',
] as const

export function trashedNotesOf(notes: Note[]) {
  return notes
    .filter((note) => note.deletedAt !== undefined)
    .sort((a, b) => (b.deletedAt ?? 0) - (a.deletedAt ?? 0))
}

export function notebookPathOf(
  notebooks: Notebook[],
  id: string | null,
  rootId: string | null,
) {
  const names: string[] = []
  const seen = new Set<string>()
  let cursor = id
  while (cursor && !seen.has(cursor)) {
    seen.add(cursor)
    const book = notebooks.find((candidate) => candidate.id === cursor)
    if (!book) break
    names.unshift(book.name)
    cursor = book.id === rootId ? null : book.parentId
  }
  return names.length ? names.join(' › ') : 'Unfiled'
}

export function subtreeIdsOf(notebooks: Notebook[], id: string) {
  const ids = new Set([id])
  for (let added = true; added;) {
    added = false
    for (const book of notebooks) {
      if (book.parentId && ids.has(book.parentId) && !ids.has(book.id)) {
        ids.add(book.id)
        added = true
      }
    }
  }
  return ids
}

export function mergeServerNote(note: Note, server: Note, keepText: boolean) {
  const { title, body } = note
  const revisions = server.revisions ?? note.revisions
  Object.assign(note, server, { revisions })
  for (const flag of optionalFlags) {
    if (!server[flag]) delete note[flag]
  }
  if (keepText) {
    note.title = title
    note.body = body
    return false
  }
  return note.body !== body
}
