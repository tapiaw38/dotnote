import { storeToRefs } from 'pinia'
import { reactive, watch } from 'vue'
import { uiStateService } from '../services/uiState/uiStateService'
import { useUiStore } from '../stores/uiStore'
import type { UiStateDocument } from '../types/uiState'
import { errorMessage } from '../utils/errors'

import { useAgent } from './useAgent'
import { useAi } from './useAi'
import { useEditorSettings } from './useEditorSettings'
import { useLibrary } from './useLibrary'
import { useNoteList } from './useNoteList'
import { usePlatform } from './usePlatform'
import { useSettings } from './useSettings'
import { useTheme } from './useTheme'

const saveDelay = 300

export function useUiStatePersistence() {
  const library = reactive({ ...useLibrary(), ...useNoteList() })
  const editor = reactive(useEditorSettings())
  const ui = useUiStore()
  const ai = useAi()
  const agent = reactive(useAgent())
  const { loadOnboarding } = useSettings()
  const { setTheme } = useTheme()
  const { has } = usePlatform()
  const { widths } = storeToRefs(ui)
  let restoring = true
  let timer: ReturnType<typeof setTimeout> | undefined
  let queued: UiStateDocument = {}

  function save(patch: UiStateDocument) {
    if (restoring) return
    queued = { ...queued, ...patch }
    clearTimeout(timer)
    timer = setTimeout(async () => {
      const batch = queued
      queued = {}
      try {
        await uiStateService.update(batch)
      } catch (error) {
        ui.error = errorMessage(error)
      }
    }, saveDelay)
  }

  async function restore() {
    try {
      const state = await uiStateService.get()
      if (state.view) ui.view = state.view
      setTheme(state.theme ?? 'system')
      ui.widths.sidebar = state.sidebarWidth ?? null
      ui.widths.list = state.listWidth ?? null
      if (typeof state.sidebarHidden === 'boolean')
        ui.sidebarHidden = state.sidebarHidden
      if (typeof state.statusesOpen === 'boolean')
        ui.statusesOpen = state.statusesOpen
      if (typeof state.tagsOpen === 'boolean') ui.tagsOpen = state.tagsOpen
      ui.tagsByCount = state.tagsByCount === true
      ui.notebooksByCount = state.notebooksByCount === true
      editor.setLineNumbers(state.lineNumbers === true)
      library.collapsed = Array.isArray(state.collapsed) ? state.collapsed : []
      library.notebookId = state.notebookId ?? null
      library.workspaceId =
        typeof state.workspaceId === 'string' ? state.workspaceId : null
      library.pinnedOnly = state.pinnedOnly === true
      library.collection = state.collection ?? null
      library.tag = state.tag ?? ''
      library.status = state.status ?? ''
      library.noteId = state.noteId ?? null
      if (Array.isArray(state.recentCommands))
        ui.recentCommands = state.recentCommands
      if (Array.isArray(state.recentNotes)) ui.recentNotes = state.recentNotes
      if (state.agentPanel) {
        agent.panel.expanded = state.agentPanel.expanded === true
        agent.resize(Number(state.agentPanel.height) || agent.panel.height)
      }
    } catch (error) {
      ui.error = errorMessage(error)
    }
  }

  function sanitizeScope() {
    const ids = new Set(library.notebooks.map((book) => book.id))
    if (library.notebookId && !ids.has(library.notebookId))
      library.notebookId = null
  }

  function track() {
    restoring = false
    watch(
      () => ui.theme,
      (theme) => save({ theme }),
    )
    watch(
      () => ui.view,
      (view) => save({ view }),
    )
    watch(
      () => widths.value.sidebar,
      (value) => save({ sidebarWidth: value }),
    )
    watch(
      () => widths.value.list,
      (value) => save({ listWidth: value }),
    )
    watch(
      () => ui.sidebarHidden,
      (value) => save({ sidebarHidden: value }),
    )
    watch(
      () => ui.statusesOpen,
      (value) => save({ statusesOpen: value }),
    )
    watch(
      () => ui.tagsOpen,
      (value) => save({ tagsOpen: value }),
    )
    watch(
      () => ui.tagsByCount,
      (value) => save({ tagsByCount: value }),
    )
    watch(
      () => ui.notebooksByCount,
      (value) => save({ notebooksByCount: value }),
    )
    watch(
      () => editor.lineNumbers,
      (value) => save({ lineNumbers: value }),
    )
    watch(
      () => ({ ...agent.panel }),
      (agentPanel) => save({ agentPanel }),
    )
    watch(
      () => [...ui.recentCommands],
      (recentCommands) => save({ recentCommands }),
    )
    watch(
      () => [...ui.recentNotes],
      (recentNotes) => save({ recentNotes }),
    )
    watch(
      () => library.collapsed,
      (value) => save({ collapsed: [...value] }),
      { deep: true },
    )
    watch(
      () => [
        library.notebookId,
        library.workspaceId,
        library.noteId,
        library.collection,
        library.pinnedOnly,
        library.tag,
        library.status,
      ],
      () =>
        save({
          notebookId: library.notebookId,
          workspaceId: library.workspaceId,
          noteId: library.noteId,
          collection: library.collection,
          pinnedOnly: library.pinnedOnly,
          tag: library.tag,
          status: library.status,
        }),
    )
  }

  async function start() {
    await Promise.all([
      editor.loadSettings(),
      loadOnboarding(),
      ai.load(),
      has('AgentAPI') ? agent.load() : undefined,
    ])
    agent.subscribe()
    await restore()
    await library.load()
    sanitizeScope()
    await library.refreshVisible()
    track()
  }

  return { start }
}
