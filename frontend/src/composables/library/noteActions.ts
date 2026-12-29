import type { NoteStatus } from '../../types/library'
import { noteStatuses } from '../../types/library'
import type { TemplateEntry } from '../../types/templates'
import type { useLibraryStore } from '../../stores/libraryStore'
import type { useNoteListStore } from '../../stores/noteListStore'
import type { useSettingsStore } from '../../stores/settingsStore'
import type { useNoteList } from '../useNoteList'
import type { useNoteSave } from '../useNoteSave'
import type { useSettings } from '../useSettings'
import type { useNotices } from '../useNotices'
import type { useUiStore } from '../../stores/uiStore'
import type { useLibrarySync } from './librarySync'

type Deps = {
  library: ReturnType<ReturnType<typeof useLibraryStore>>
  list: ReturnType<ReturnType<typeof useNoteListStore>>
  settings: ReturnType<ReturnType<typeof useSettingsStore>>
  notes: ReturnType<typeof useNoteList>
  noteSave: ReturnType<typeof useNoteSave>
  preferences: ReturnType<typeof useSettings>
  notices: ReturnType<typeof useNotices>
  ui: ReturnType<typeof useUiStore>
  sync: ReturnType<typeof useLibrarySync>
}

export function useNoteActions(deps: Deps) {
  const {
    library,
    list,
    settings,
    notes,
    noteSave,
    preferences,
    notices,
    ui,
    sync,
  } = deps
  const { flushSave, applyServerNote } = noteSave
  const { completeGoal } = preferences
  const { fail } = notices
  const { reloadAll, mutate, change } = sync

  const scopeNotebook = () => {
    const home = library.hasNotebook(settings.defaultNotebook)
      ? settings.defaultNotebook
      : null
    return list.notebookId ?? list.workspaceId ?? home
  }

  const scopeTags = () => (list.tag ? [list.tag] : [])

  function blankNote(
    title: string,
    notebookId: string | null,
    status: NoteStatus,
  ) {
    const now = Date.now()
    return {
      id: crypto.randomUUID(),
      notebookId,
      title,
      body: '',
      tags: scopeTags(),
      status,
      createdAt: now,
      updatedAt: now,
    }
  }

  async function createNote(template: TemplateEntry | null = null) {
    await mutate(async () => {
      const status = (list.status || 'Active') as NoteStatus
      const notebookId = scopeNotebook()
      const created = template
        ? await library.createFromTemplate(
            template.id,
            notebookId,
            scopeTags(),
            status,
          )
        : await library.addNote(blankNote('', notebookId, status))
      if (list.pinnedOnly)
        created.pinned = (await library.setPinned(created.id, true)).pinned
      if (template) library.prepend(created)
      notes.leaveWorkspaceFor(created.notebookId)
      list.collection = null
      list.pinnedOnly = false
      list.search = ''
      await notes.refreshVisible()
      list.noteId = created.id
      ui.requestTitleFocus()
      await completeGoal('note')
      if (template) await completeGoal('template')
    })
  }

  async function createLinkedNote(title: string) {
    await flushSave()
    try {
      const notebookId =
        list.notebookId ?? list.workspaceId ?? settings.defaultNotebook ?? null
      const home = library.hasNotebook(notebookId) ? notebookId : null
      return await library.addNote(
        blankNote(title.trim() || 'Untitled note', home, 'Active'),
      )
    } catch (error) {
      fail(error)
      return null
    }
  }

  async function duplicateSelected() {
    const source = library.findNote(list.noteId)
    if (!source) return
    await mutate(async () => {
      const copy = await library.duplicate(source.id)
      list.resetScope()
      await notes.refreshVisible()
      list.noteId = copy.id
    })
  }

  async function togglePinSelected() {
    const note = library.findNote(list.noteId)
    if (note) await change(() => library.setPinned(note.id, !note.pinned))
  }

  async function trashSelected() {
    const note = library.findNote(list.noteId)
    if (note) await change(() => library.trash(note.id))
  }

  async function restoreNote(id: string) {
    await mutate(async () => {
      applyServerNote(await library.restore(id))
      await notes.openNote(id)
    })
  }

  async function deleteNoteForever(id: string) {
    await mutate(async () => {
      await library.removeForever(id)
      notes.syncCollection()
    })
  }

  async function restoreRevision(id: string, index: number) {
    await mutate(async () => {
      await library.restoreRevision(id, index)
      await reloadAll()
      ui.requestEditorReload()
    })
  }

  return {
    createNote,
    createLinkedNote,
    duplicateSelected,
    togglePinSelected,
    trashSelected,
    restoreNote,
    deleteNoteForever,
    restoreRevision,
    setStatusOf: async (id: string, status: NoteStatus) => {
      if (noteStatuses.includes(status))
        await change(() => library.setStatus(id, status))
    },
    moveNote: (id: string, notebookId: string | null) =>
      change(() => library.move(id, notebookId)),
    moveNoteKeepingItOpen: (id: string, notebookId: string | null) =>
      change(() => {
        list.keptNoteId = id
        return library.move(id, notebookId)
      }),
    setTags: (id: string, tags: string[]) =>
      change(() => library.setTags(id, tags)),
  }
}
