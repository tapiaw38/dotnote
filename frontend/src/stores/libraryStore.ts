import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import type { LibraryService } from '../services/library/libraryService'
import type {
  BulkOp,
  Library,
  Note,
  NoteStatus,
  Notebook,
  NotebookTemplateOption,
} from '../types/library'

const optionalFlags = [
  'deletedAt',
  'pinned',
  'agentUnread',
  'conflictCopy',
  'published',
  'sourceTemplateId',
] as const

export const useLibraryStore = (service: LibraryService) =>
  defineStore('library', () => {
    const library = ref<Library | null>(null)
    const loadError = ref('')
    const notebookTemplates = ref<NotebookTemplateOption[]>([])

    const notebooks = computed(() => library.value?.notebooks ?? [])
    const allNotes = computed(() => library.value?.notes ?? [])
    const activeNotes = computed(() =>
      allNotes.value.filter((note) => note.deletedAt === undefined),
    )
    const trashedNotes = computed(() =>
      allNotes.value
        .filter((note) => note.deletedAt !== undefined)
        .sort((a, b) => (b.deletedAt ?? 0) - (a.deletedAt ?? 0)),
    )
    const statusCounts = computed(() =>
      countBy(activeNotes.value.map((note) => note.status)),
    )
    const notebookCounts = computed(() =>
      countBy(activeNotes.value.map((note) => note.notebookId)),
    )
    const tagCounts = computed(() =>
      [
        ...countBy(
          activeNotes.value.flatMap((note) => [...new Set(note.tags)]),
        ),
      ].sort(([a], [b]) => a.localeCompare(b)),
    )

    function countBy<Key>(keys: Key[]) {
      const counts = new Map<Key, number>()
      for (const key of keys) counts.set(key, (counts.get(key) ?? 0) + 1)
      return counts
    }

    const findNote = (id: string | null) =>
      allNotes.value.find((note) => note.id === id) ?? null
    const findNotebook = (id: string | null) =>
      notebooks.value.find((book) => book.id === id)
    const hasNotebook = (id: string | null) => Boolean(findNotebook(id))
    const notebookName = (id: string | null) =>
      id ? (findNotebook(id)?.name ?? 'Unfiled') : 'Unfiled'
    const notebookIcon = (id: string | null) =>
      id ? findNotebook(id)?.icon : undefined

    function notebookPath(id: string | null) {
      const names: string[] = []
      const seen = new Set<string>()
      let cursor = id
      while (cursor && !seen.has(cursor)) {
        seen.add(cursor)
        const book = findNotebook(cursor)
        if (!book) break
        names.unshift(book.name)
        cursor = book.parentId
      }
      return names.length ? names.join(' › ') : 'Unfiled'
    }

    function subtreeIds(id: string) {
      const ids = new Set([id])
      for (let added = true; added;) {
        added = false
        for (const book of notebooks.value) {
          if (book.parentId && ids.has(book.parentId) && !ids.has(book.id)) {
            ids.add(book.id)
            added = true
          }
        }
      }
      return ids
    }

    const fetch = () => service.load()

    function replace(next: Library) {
      library.value = next
      loadError.value = ''
    }

    async function refresh() {
      library.value = await service.load()
    }

    function failLoad(message: string) {
      loadError.value = message
    }

    function prepend(note: Note) {
      library.value?.notes.unshift(note)
    }

    function adopt(server: Note, keepText: boolean) {
      const note = findNote(server.id)
      if (!note) return false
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

    function editText(id: string, patch: { title?: string; body?: string }) {
      const note = findNote(id)
      if (!note) return
      Object.assign(note, patch, { updatedAt: Date.now() })
    }

    async function addNote(note: Note) {
      const created = await service.createNote(note)
      prepend(created)
      return created
    }

    const createFromTemplate = (
      templateId: string,
      notebookId: string | null,
      tags: string[],
      status: NoteStatus,
    ) => service.createFromTemplate(templateId, notebookId, tags, status)

    async function duplicate(id: string) {
      const copy = await service.duplicateNote(id)
      prepend(copy)
      return copy
    }

    async function removeForever(id: string) {
      await service.deleteNote(id)
      if (library.value)
        library.value.notes = library.value.notes.filter(
          (note) => note.id !== id,
        )
    }

    async function renameNotebook(id: string, name: string) {
      await service.renameNotebook(id, name)
      const book = findNotebook(id)
      if (book) book.name = name
    }

    async function setNotebookIcon(id: string, icon: string | null) {
      const value = icon?.trim()
      await service.setNotebookIcon(id, icon ? (value ?? '') : null)
      const book = findNotebook(id)
      if (!book) return
      if (value) book.icon = value
      else delete book.icon
    }

    async function addNotebook(book: Notebook) {
      await service.addNotebook(book)
      library.value?.notebooks.push(book)
    }

    async function loadNotebookTemplates() {
      notebookTemplates.value = await service.notebookTemplates()
    }

    return {
      library,
      loadError,
      notebookTemplates,
      notebooks,
      allNotes,
      activeNotes,
      trashedNotes,
      statusCounts,
      notebookCounts,
      tagCounts,
      findNote,
      hasNotebook,
      notebookName,
      notebookIcon,
      notebookPath,
      subtreeIds,
      fetch,
      replace,
      refresh,
      failLoad,
      prepend,
      adopt,
      editText,
      addNote,
      createFromTemplate,
      duplicate,
      removeForever,
      renameNotebook,
      setNotebookIcon,
      addNotebook,
      loadNotebookTemplates,
      setStatus: (id: string, status: string) => service.setStatus(id, status),
      move: (id: string, notebookId: string | null) =>
        service.moveNote(id, notebookId),
      setTags: (id: string, tags: string[]) => service.setTags(id, tags),
      setPinned: (id: string, pinned: boolean) => service.setPinned(id, pinned),
      markUnread: (id: string, unread: boolean) =>
        service.markUnread(id, unread),
      updateBody: (id: string, body: string) =>
        service.updateNoteBody(id, body),
      trash: (id: string) => service.trashNote(id),
      restore: (id: string) => service.restoreNote(id),
      restoreRevision: (id: string, index: number) =>
        service.restoreRevision(id, index),
      bulkUpdate: (ids: string[], op: BulkOp) => service.bulkUpdate(ids, op),
      bulkRestore: (notes: Note[]) => service.bulkRestore(notes),
      reorderNotes: (ids: string[]) => service.reorderNotes(ids),
      reorderNotebook: (
        id: string,
        parentId: string | null,
        beforeId: string | null,
        afterId: string | null,
      ) => service.reorderNotebook(id, parentId, beforeId, afterId),
      moveNotebook: (id: string, parentId: string | null) =>
        service.moveNotebook(id, parentId),
      deleteNotebook: (id: string) => service.deleteNotebook(id),
      createNotebookFromTemplate: (id: string) =>
        service.createFromNotebookTemplate(id),
    }
  })
