import { computed } from 'vue'
import { libraryService } from '../services/library/libraryService'
import { settingsService } from '../services/settings/settingsService'
import { templateService } from '../services/templates/templateService'
import { useLibraryStore } from '../stores/libraryStore'
import { useNoteListStore } from '../stores/noteListStore'
import { useSettingsStore } from '../stores/settingsStore'
import { useTemplateStore } from '../stores/templateStore'
import type { CollectionItem, Note } from '../types/library'

export function useNoteScope() {
  const library = useLibraryStore(libraryService)()
  const list = useNoteListStore(libraryService)()
  const settings = useSettingsStore(settingsService)()
  const templates = useTemplateStore(templateService, libraryService)()

  const workspaceIds = computed(() =>
    list.workspaceId && library.hasNotebook(list.workspaceId)
      ? library.subtreeIds(list.workspaceId)
      : null,
  )

  const inWorkspace = (notebookId: string | null) =>
    !workspaceIds.value ||
    (notebookId !== null && workspaceIds.value.has(notebookId))

  const workspaceNotes = computed(() =>
    library.activeNotes.filter((note) => inWorkspace(note.notebookId)),
  )

  function leaveWorkspaceFor(notebookId: string | null) {
    if (!inWorkspace(notebookId)) list.workspaceId = null
  }

  function reconcileWorkspace() {
    if (!library.library) return
    if (list.workspaceId && !library.hasNotebook(list.workspaceId))
      list.workspaceId = null
    if (list.notebookId && !inWorkspace(list.notebookId)) list.notebookId = null
  }

  const scopedNotes = computed<Note[]>(() => {
    if (list.collection === 'trash') return library.trashedNotes
    if (list.collection === 'templates') return []
    const byId = new Map(library.allNotes.map((note) => [note.id, note]))
    return list.visibleIds.flatMap((id) => byId.get(id) ?? [])
  })

  const collectionItems = computed<CollectionItem[]>(() => {
    const text = list.search.trim().toLocaleLowerCase()
    const matches = (title: string, body: string) =>
      !text || `${title}\n${body}`.toLocaleLowerCase().includes(text)
    if (list.collection === 'trash') {
      return library.trashedNotes
        .filter((note) => matches(note.title, note.body))
        .map((note) => ({
          id: note.id,
          title: note.title,
          body: note.body,
          group: '',
          deletedAt: note.deletedAt,
          notebookId: note.notebookId,
        }))
    }
    if (list.collection !== 'templates') return []
    return [...templates.allTemplates]
      .sort((a, b) => Number(b.custom) - Number(a.custom))
      .filter((template) => matches(template.title, template.body))
      .map((template) => ({
        id: template.id,
        title: template.title,
        body: template.body,
        group: template.custom ? 'Custom' : template.category || 'Built-in',
        template,
      }))
  })

  const collectionSelected = computed(
    () =>
      collectionItems.value.find((item) => item.id === list.collectionId) ??
      null,
  )

  function syncCollection() {
    if (collectionItems.value.some((item) => item.id === list.collectionId))
      return
    list.collectionId =
      list.collection === 'templates'
        ? null
        : (collectionItems.value[0]?.id ?? null)
  }

  const keepsOpenNote = () =>
    list.noteId !== null &&
    list.noteId === list.keptNoteId &&
    library.activeNotes.some((note) => note.id === list.noteId)

  function syncSelection() {
    if (list.collection) return syncCollection()
    if (keepsOpenNote()) return
    if (!scopedNotes.value.some((note) => note.id === list.noteId))
      list.noteId = scopedNotes.value[0]?.id ?? null
  }

  async function refreshVisible() {
    reconcileWorkspace()
    if (await list.query(settings.order)) syncSelection()
  }

  return {
    workspaceIds,
    workspaceNotes,
    leaveWorkspaceFor,
    scopedNotes,
    collectionItems,
    collectionSelected,
    syncCollection,
    refreshVisible,
  }
}
