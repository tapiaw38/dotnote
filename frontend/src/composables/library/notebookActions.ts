import type { useLibraryStore } from '../../stores/libraryStore'
import type { useNoteListStore } from '../../stores/noteListStore'
import type { useSettingsStore } from '../../stores/settingsStore'
import type { useNoteList } from '../useNoteList'
import type { useTemplates } from '../useTemplates'
import type { useSettings } from '../useSettings'
import type { useNotices } from '../useNotices'
import type { useUiStore } from '../../stores/uiStore'
import type { useLibrarySync } from './librarySync'

type Deps = {
  library: ReturnType<ReturnType<typeof useLibraryStore>>
  list: ReturnType<ReturnType<typeof useNoteListStore>>
  settings: ReturnType<ReturnType<typeof useSettingsStore>>
  notes: ReturnType<typeof useNoteList>
  templates: ReturnType<typeof useTemplates>
  preferences: ReturnType<typeof useSettings>
  notices: ReturnType<typeof useNotices>
  ui: ReturnType<typeof useUiStore>
  sync: ReturnType<typeof useLibrarySync>
}

export function useNotebookActions(deps: Deps) {
  const {
    library,
    list,
    settings,
    notes,
    templates,
    preferences,
    notices,
    ui,
    sync,
  } = deps
  const { loadTemplates } = templates
  const { completeGoal } = preferences
  const { attempt } = notices
  const { reloadAll, mutate } = sync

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
      if (list.workspaceId) {
        await library.moveNotebook(root.id, list.workspaceId)
        await library.refresh()
      }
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
      const parent = parentId ?? list.workspaceId
      const book = { id: crypto.randomUUID(), name, parentId: parent }
      await library.addNotebook(book)
      list.expand(parent)
      notes.leaveWorkspaceFor(book.id)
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
    const placed = targetId === list.workspaceId ? 'inside' : position
    const parentId = placed === 'inside' ? targetId : target.parentId
    const beforeId = placed === 'before' ? targetId : null
    const afterId = placed === 'after' ? targetId : null
    await mutate(async () => {
      await library.reorderNotebook(id, parentId, beforeId, afterId)
      await reloadAll()
      list.expand(parentId)
    })
  }

  return {
    deleteNotebook,
    moveNotebook,
    createNotebook,
    createNotebookFromTemplate,
    moveNoteDrop,
    moveNotebookDrop,
    renameNotebook: (id: string, name: string) =>
      mutate(() => library.renameNotebook(id, name)),
    setNotebookIcon: (id: string, icon: string | null) =>
      mutate(() => library.setNotebookIcon(id, icon)),
    loadNotebookTemplates: () => attempt(library.loadNotebookTemplates),
  }
}
