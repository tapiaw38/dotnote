import { storeToRefs } from 'pinia'
import { libraryService } from '../services/library/libraryService'
import { settingsService } from '../services/settings/settingsService'
import { useLibraryStore } from '../stores/libraryStore'
import { useNoteListStore } from '../stores/noteListStore'
import { useSettingsStore } from '../stores/settingsStore'
import { useUiStore } from '../stores/uiStore'
import type { NoteOrder } from '../types/library'
import { useNoteSave } from './useNoteSave'
import { useNoteScope } from './useNoteScope'
import { useNotices } from './useNotices'
import { useScopeSummary } from './noteList/scopeSummary'
import { useScopeNavigation } from './noteList/scopeNavigation'
import { useUnreadNotes } from './noteList/unreadNotes'
import { useNoteSelection } from './noteList/noteSelection'

const searchDelay = 120

export function useNoteList() {
  const library = useLibraryStore(libraryService)()
  const list = useNoteListStore(libraryService)()
  const settings = useSettingsStore(settingsService)()
  const scope = useNoteScope()
  const noteSave = useNoteSave()
  const notices = useNotices()
  const ui = useUiStore()
  const refs = storeToRefs(list)
  const { order } = storeToRefs(settings)
  let searchTimer: ReturnType<typeof setTimeout> | undefined

  const context = { library, list, scope, noteSave, notices, ui }
  const summary = useScopeSummary(context)
  const navigation = useScopeNavigation(context)
  const unread = useUnreadNotes(context)
  const selection = useNoteSelection({ ...context, navigation, unread })
  const { changeScope, showScope, ...navigationActions } = navigation

  function setSearch(value: string) {
    list.search = value
    list.keptNoteId = null
    clearTimeout(searchTimer)
    searchTimer = setTimeout(
      () => void scope.refreshVisible().catch(notices.fail),
      searchDelay,
    )
  }

  async function setOrder(next: NoteOrder) {
    await notices.attempt(async () => {
      await settings.update({ order: next })
      await scope.refreshVisible()
    })
  }

  return {
    ...refs,
    order,
    workspaceIds: scope.workspaceIds,
    workspaceNotes: scope.workspaceNotes,
    ...summary,
    leaveWorkspaceFor: scope.leaveWorkspaceFor,
    scopedNotes: scope.scopedNotes,
    collectionItems: scope.collectionItems,
    collectionSelected: scope.collectionSelected,
    syncCollection: scope.syncCollection,
    refreshVisible: () => notices.attempt(scope.refreshVisible),
    resetScope: list.resetScope,
    clearSelection: list.clearSelection,
    toggleCollapsed: list.toggleCollapsed,
    changeScope,
    ...navigationActions,
    ...selection,
    ...unread,
    setSearch,
    setOrder,
  }
}
