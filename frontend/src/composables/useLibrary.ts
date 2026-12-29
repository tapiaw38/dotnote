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
import { useNoteList } from './useNoteList'
import { useNoteSave } from './useNoteSave'
import { useNotices } from './useNotices'
import { useSettings } from './useSettings'
import { useTemplates } from './useTemplates'
import { useLibrarySync } from './library/librarySync'
import { useNoteActions } from './library/noteActions'
import { useBulkActions } from './library/bulkActions'
import { useNotebookActions } from './library/notebookActions'

export function useLibrary() {
  const library = useLibraryStore(libraryService)()
  const list = useNoteListStore(libraryService)()
  const save = useNoteSaveStore(libraryService)()
  const settings = useSettingsStore(settingsService)()
  const templateStore = useTemplateStore(templateService, libraryService)()
  const notes = useNoteList()
  const noteSave = useNoteSave()
  const templates = useTemplates()
  const preferences = useSettings()
  const notices = useNotices()
  const ui = useUiStore()
  const refs = storeToRefs(library)

  const stores = { library, list, save, settings, templateStore }
  const context = {
    ...stores,
    notes,
    noteSave,
    templates,
    preferences,
    notices,
    ui,
  }
  const sync = useLibrarySync(context)
  const actions = { ...context, sync }

  return {
    ...refs,
    findNote: library.findNote,
    notebookName: library.notebookName,
    notebookPath: (id: string | null) =>
      library.notebookPath(id, list.workspaceId),
    notebookIcon: library.notebookIcon,
    subtreeIds: library.subtreeIds,
    load: sync.load,
    reload: sync.reload,
    refreshExternal: sync.refreshExternal,
    adoptAgentNote: sync.adoptAgentNote,
    ...useNoteActions(actions),
    ...useBulkActions(actions),
    ...useNotebookActions(actions),
  }
}
