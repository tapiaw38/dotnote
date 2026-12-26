import { storeToRefs } from 'pinia'
import { libraryService } from '../services/library/libraryService'
import { settingsService } from '../services/settings/settingsService'
import { templateService } from '../services/templates/templateService'
import { useLibraryStore } from '../stores/libraryStore'
import { useNoteListStore } from '../stores/noteListStore'
import { useNoteSaveStore } from '../stores/noteSaveStore'
import { useSettingsStore } from '../stores/settingsStore'
import { useTemplateStore } from '../stores/templateStore'
import { useUiStore } from '../stores/uiStore'
import type { AgentProposal } from '../types/agent'
import type { BulkOp, Library, NoteStatus } from '../types/library'
import { noteStatuses } from '../types/library'
import type { TemplateEntry } from '../types/templates'
import { UserError, errorMessage } from '../utils/errors'
import { useNoteList } from './useNoteList'
import { useNoteSave } from './useNoteSave'
import { useNotices } from './useNotices'
import { useSettings } from './useSettings'
import { useTemplates } from './useTemplates'

export function useLibrary() {
  const library = useLibraryStore(libraryService)()
  const list = useNoteListStore(libraryService)()
  const save = useNoteSaveStore(libraryService)()
  const settings = useSettingsStore(settingsService)()
  const templateStore = useTemplateStore(templateService, libraryService)()
  const notes = useNoteList()
  const { flushSave, applyServerNote } = useNoteSave()
  const { loadTemplates } = useTemplates()
  const { completeGoal } = useSettings()
  const { fail, attempt } = useNotices()
  const ui = useUiStore()
  const refs = storeToRefs(library)

  function rememberAgentChanges(next: Library) {
    if (useSettingsStore(settingsService)().settings.hideAgentChanges) return
    for (const note of next.notes) {
      const previous = note.agentUnread ? library.findNote(note.id) : undefined
      if (previous && previous.body !== note.body)
        ui.rememberAgentChange(note.id, previous.body)
    }
  }

  function replaceLibrary(next: Library) {
    const before = library.findNote(list.noteId)
    const beforeBody = before?.body
    rememberAgentChanges(next)
    library.replace(next)
    const after = library.findNote(list.noteId)
    if (
      after &&
      after.id === before?.id &&
      after.body !== beforeBody &&
      !save.hasBase(after.id)
    ) {
      ui.requestEditorReload()
    }
  }

  async function reloadAll() {
    replaceLibrary(await library.fetch())
    await loadTemplates()
    await notes.refreshVisible()
  }

  const reload = () => attempt(reloadAll)

  async function load() {
    try {
      library.replace(await library.fetch())
      await loadTemplates()
      await notes.refreshVisible()
    } catch (error) {
      library.failLoad(errorMessage(error))
      fail(error)
    }
  }

  async function refreshExternal() {
    if (save.status !== 'failed') await flushSave()
    if (save.status === 'failed') return true
    const revision = save.run
    const stale = () => revision !== save.run || save.hasPending()
    try {
      const next = await library.fetch()
      if (stale()) return false
      const catalog = await templateStore.fetchCatalog()
      if (stale()) return false
      replaceLibrary(next)
      templateStore.replace(catalog, next.templates ?? [])
      await notes.refreshVisible()
    } catch (error) {
      fail(error)
    }
    return true
  }

  async function mutate(task: () => Promise<void>) {
    try {
      await flushSave()
      await task()
    } catch (error) {
      fail(error)
      await reloadAll().catch(fail)
      throw error
    }
  }

  async function change(
    update: () => Promise<Parameters<typeof applyServerNote>[0]>,
  ) {
    await mutate(async () => {
      applyServerNote(await update())
      await notes.refreshVisible()
    })
  }

  const scopeNotebook = () => {
    const home = library.hasNotebook(settings.defaultNotebook)
      ? settings.defaultNotebook
      : null
    return list.notebookId ?? home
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
      const notebookId = list.notebookId ?? settings.defaultNotebook ?? null
      const home = library.hasNotebook(notebookId) ? notebookId : null
      return await library.addNote(
        blankNote(title.trim() || 'Untitled note', home, 'Active'),
      )
    } catch (error) {
      fail(error)
      return null
    }
  }

  async function performBulk(label: string, op: BulkOp) {
    const single = list.noteId ? [list.noteId] : []
    const ids = list.selection.length > 1 ? [...list.selection] : single
    if (!ids.length) return
    await mutate(async () => {
      const previous = await library.bulkUpdate(ids, op)
      list.bulkUndo = { label, notes: previous }
      await library.refresh()
      await notes.refreshVisible()
      list.selection = list.selection.filter((id) => {
        const note = library.findNote(id)
        return note && (op.kind === 'trash') === (note.deletedAt !== undefined)
      })
    })
  }

  async function undoBulk() {
    const undo = list.bulkUndo
    if (!undo) return
    await mutate(async () => {
      await library.bulkRestore(undo.notes)
      list.bulkUndo = null
      await library.refresh()
      await notes.refreshVisible()
      ui.notify('Bulk action undone.')
    })
  }

  async function applyProposal(proposal: AgentProposal) {
    await flushSave()
    if (!library.hasNotebook(proposal.notebookId))
      throw new UserError('The destination notebook no longer exists.')
    if (proposal.kind === 'create') {
      const now = Date.now()
      const created = await library.addNote({
        id: crypto.randomUUID(),
        notebookId: proposal.notebookId,
        title: proposal.title,
        body: proposal.after,
        tags: [],
        status: 'Active',
        createdAt: now,
        updatedAt: now,
        ...(proposal.templateId && { sourceTemplateId: proposal.templateId }),
      })
      await notes.markUnread(created.id, true)
      await notes.refreshVisible()
      return created.id
    }
    const previous = library.findNote(proposal.noteId)?.body
    if (
      proposal.kind !== 'status' &&
      previous !== undefined &&
      !useSettingsStore(settingsService)().settings.hideAgentChanges
    )
      ui.rememberAgentChange(proposal.noteId, previous)
    const saved =
      proposal.kind === 'status'
        ? await library.setStatus(proposal.noteId, proposal.after)
        : await library.updateBody(proposal.noteId, proposal.after)
    applyServerNote(saved)
    await notes.markUnread(saved.id, true)
    await notes.refreshVisible()
    ui.requestEditorReload()
    return saved.id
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

  async function deleteNotebook(id: string) {
    const ids = library.subtreeIds(id)
    await mutate(async () => {
      await library.deleteNotebook(id)
      await reloadAll()
      if (list.notebookId && ids.has(list.notebookId)) {
        list.notebookId = null
        await notes.refreshVisible()
      }
      list.expand(ids)
    })
  }

  async function moveNotebook(id: string, parentId: string | null) {
    await mutate(async () => {
      await library.moveNotebook(id, parentId)
      await reloadAll()
      list.expand(parentId)
      await notes.showNotebook(id)
    })
  }

  async function createNotebookFromTemplate(templateId: string) {
    await mutate(async () => {
      const root = await library.createNotebookFromTemplate(templateId)
      await library.refresh()
      await loadTemplates()
      list.collapsed = []
      list.clearSelection()
      list.resetScope()
      list.notebookId = root.id
      await notes.refreshVisible()
      await completeGoal('notebook')
    })
  }

  async function createNotebook(name: string, parentId: string | null = null) {
    await mutate(async () => {
      const book = { id: crypto.randomUUID(), name, parentId }
      await library.addNotebook(book)
      list.expand(parentId)
      list.resetScope()
      list.notebookId = book.id
      await notes.refreshVisible()
      await completeGoal('notebook')
    })
  }

  async function moveNoteDrop(
    id: string,
    targetId: string,
    position: 'before' | 'after',
  ) {
    if (id === targetId) return
    const ids = list.visibleIds.filter((item) => item !== id)
    const at = ids.indexOf(targetId)
    if (at < 0 || ids.length === list.visibleIds.length) return
    ids.splice(position === 'before' ? at : at + 1, 0, id)
    await mutate(async () => {
      await library.reorderNotes(ids)
      if (settings.order !== 'manual') await notes.setOrder('manual')
      await reloadAll()
    })
  }

  async function moveNotebookDrop(
    id: string,
    targetId: string,
    position: 'before' | 'after' | 'inside',
  ) {
    const target = library.notebooks.find((item) => item.id === targetId)
    if (!target) return
    if (id === targetId && position === 'inside') return
    if (library.subtreeIds(id).has(targetId)) {
      ui.error = 'A notebook cannot be moved into itself or its descendants.'
      return
    }
    const parentId = position === 'inside' ? targetId : target.parentId
    const beforeId = position === 'before' ? targetId : null
    const afterId = position === 'after' ? targetId : null
    await mutate(async () => {
      await library.reorderNotebook(id, parentId, beforeId, afterId)
      await reloadAll()
      list.expand(parentId)
    })
  }

  return {
    ...refs,
    findNote: library.findNote,
    notebookName: library.notebookName,
    notebookPath: library.notebookPath,
    notebookIcon: library.notebookIcon,
    subtreeIds: library.subtreeIds,
    load,
    reload,
    refreshExternal,
    createNote,
    createLinkedNote,
    applyProposal,
    duplicateSelected,
    togglePinSelected,
    trashSelected,
    restoreNote,
    deleteNoteForever,
    restoreRevision,
    deleteNotebook,
    moveNotebook,
    createNotebook,
    createNotebookFromTemplate,
    moveNoteDrop,
    moveNotebookDrop,
    undoBulk,
    setStatusOf: async (id: string, status: NoteStatus) => {
      if (noteStatuses.includes(status))
        await change(() => library.setStatus(id, status))
    },
    moveNote: (id: string, notebookId: string | null) =>
      change(() => library.move(id, notebookId)),
    setTags: (id: string, tags: string[]) =>
      change(() => library.setTags(id, tags)),
    bulkMove: (notebookId: string | null) =>
      performBulk('move', { kind: 'move', notebookId }),
    bulkAddTag: (tag: string) =>
      performBulk('add tag', { kind: 'addTag', tag }),
    bulkRemoveTag: (tag: string) =>
      performBulk('remove tag', { kind: 'removeTag', tag }),
    bulkStatus: (status: NoteStatus) =>
      performBulk('status', { kind: 'status', status }),
    bulkPin: (pinned: boolean) =>
      performBulk(pinned ? 'pin' : 'unpin', { kind: pinned ? 'pin' : 'unpin' }),
    bulkTrash: () => performBulk('trash', { kind: 'trash' }),
    renameNotebook: (id: string, name: string) =>
      mutate(() => library.renameNotebook(id, name)),
    setNotebookIcon: (id: string, icon: string | null) =>
      mutate(() => library.setNotebookIcon(id, icon)),
    loadNotebookTemplates: () => attempt(library.loadNotebookTemplates),
  }
}
