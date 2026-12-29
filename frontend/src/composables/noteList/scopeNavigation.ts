import type { Collection } from '../../types/library'
import type { useNoteListStore } from '../../stores/noteListStore'
import type { useNoteScope } from '../useNoteScope'
import type { useNoteSave } from '../useNoteSave'
import type { useNotices } from '../useNotices'

type Deps = {
  list: ReturnType<ReturnType<typeof useNoteListStore>>
  scope: ReturnType<typeof useNoteScope>
  noteSave: ReturnType<typeof useNoteSave>
  notices: ReturnType<typeof useNotices>
}

export function useScopeNavigation(deps: Deps) {
  const { list, scope, noteSave, notices } = deps
  const { workspaceNotes, leaveWorkspaceFor, refreshVisible } = scope
  const { flushSave } = noteSave
  const { attempt } = notices

  async function changeScope(change: () => void) {
    await flushSave()
    list.clearSelection()
    list.keptNoteId = null
    change()
    await attempt(refreshVisible)
  }

  const showScope = (apply: () => void) =>
    changeScope(() => {
      list.resetScope()
      apply()
    })

  const showNotebook = (id: string) =>
    showScope(() => {
      leaveWorkspaceFor(id)
      list.notebookId = id
    })

  return {
    changeScope,
    showScope,
    showNotebook,
    openNotebook: showNotebook,
    enterWorkspace: (id: string) =>
      changeScope(() => {
        list.resetScope()
        list.workspaceId = id
      }),
    leaveWorkspace: () => changeScope(() => (list.workspaceId = null)),
    showAllNotes: () => showScope(() => undefined),
    openTag: (tag: string) =>
      showScope(() => {
        if (!workspaceNotes.value.some((note) => note.tags.includes(tag)))
          list.workspaceId = null
        list.tag = tag
      }),
    showStatus(status: string) {
      const active = list.status === status
      return showScope(() => (list.status = active ? '' : status))
    },
    showTag(tag: string) {
      const active = list.tag === tag
      return showScope(() => (list.tag = active ? '' : tag))
    },
    showPinned() {
      const active = list.pinnedOnly
      return showScope(() => (list.pinnedOnly = !active))
    },
    showUnread() {
      const active = list.unreadOnly
      return showScope(() => (list.unreadOnly = !active))
    },
    showCollection(collection: Exclude<Collection, null>) {
      const active = list.collection === collection
      return changeScope(() => {
        if (list.collection !== collection) list.collectionId = null
        list.resetScope()
        list.collection = active ? null : collection
        if (list.collection) list.noteId = null
      })
    },
    setFilters: (status: string, tag: string) =>
      changeScope(() => {
        list.status = status
        list.tag = tag
      }),
    async navigateTo(notebookId: string | null, noteId: string) {
      await showScope(() => {
        leaveWorkspaceFor(notebookId)
        list.notebookId = notebookId
      })
      list.noteId = noteId
    },
    selectCollectionItem: (id: string) => (list.collectionId = id),
  }
}
