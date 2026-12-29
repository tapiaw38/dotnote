import { settingsService } from '../../services/settings/settingsService'
import type { Library, Note } from '../../types/library'
import { errorMessage } from '../../utils/errors'
import type { useLibraryStore } from '../../stores/libraryStore'
import type { useNoteListStore } from '../../stores/noteListStore'
import type { useNoteSaveStore } from '../../stores/noteSaveStore'
import { useSettingsStore } from '../../stores/settingsStore'
import type { useTemplateStore } from '../../stores/templateStore'
import type { useNoteList } from '../useNoteList'
import type { useNoteSave } from '../useNoteSave'
import type { useTemplates } from '../useTemplates'
import type { useNotices } from '../useNotices'
import type { useUiStore } from '../../stores/uiStore'

type Deps = {
  library: ReturnType<ReturnType<typeof useLibraryStore>>
  list: ReturnType<ReturnType<typeof useNoteListStore>>
  save: ReturnType<ReturnType<typeof useNoteSaveStore>>
  templateStore: ReturnType<ReturnType<typeof useTemplateStore>>
  notes: ReturnType<typeof useNoteList>
  noteSave: ReturnType<typeof useNoteSave>
  templates: ReturnType<typeof useTemplates>
  notices: ReturnType<typeof useNotices>
  ui: ReturnType<typeof useUiStore>
}

export function useLibrarySync(deps: Deps) {
  const {
    library,
    list,
    save,
    templateStore,
    notes,
    noteSave,
    templates,
    notices,
    ui,
  } = deps
  const { flushSave, applyServerNote } = noteSave
  const { loadTemplates } = templates
  const { fail, attempt } = notices

  function rememberAgentChanges(next: Library) {
    for (const note of next.notes)
      if (note.agentUnread) rememberAgentChange(note)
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

  function rememberAgentChange(next: Note) {
    if (useSettingsStore(settingsService)().settings.hideAgentChanges) return
    const previous = library.findNote(next.id)
    if (previous && previous.body !== next.body)
      ui.rememberAgentChange(next.id, previous.body)
  }

  async function adoptAgentNote(note: Note) {
    if (library.findNote(note.id)) {
      rememberAgentChange(note)
      applyServerNote(note)
      ui.requestEditorReload()
    } else library.prepend(note)
    await notes.refreshVisible()
  }

  return {
    reload,
    load,
    refreshExternal,
    reloadAll,
    mutate,
    change,
    adoptAgentNote,
  }
}
