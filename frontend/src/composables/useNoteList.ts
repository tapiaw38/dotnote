import { storeToRefs } from 'pinia'
import { computed } from 'vue'
import { libraryService } from '../services/library/libraryService'
import { settingsService } from '../services/settings/settingsService'
import { useLibraryStore } from '../stores/libraryStore'
import { useNoteListStore } from '../stores/noteListStore'
import { useSettingsStore } from '../stores/settingsStore'
import { useUiStore } from '../stores/uiStore'
import type { Collection, NoteOrder } from '../types/library'
import { statusCountsOf, tagCountsOf } from '../utils/noteCounts'
import { useNoteSave } from './useNoteSave'
import { useNoteScope } from './useNoteScope'
import { useNotices } from './useNotices'

const searchDelay = 120

export function useNoteList() {
  const library = useLibraryStore(libraryService)()
  const list = useNoteListStore(libraryService)()
  const settings = useSettingsStore(settingsService)()
  const {
    workspaceIds,
    workspaceNotes,
    leaveWorkspaceFor,
    scopedNotes,
    collectionItems,
    collectionSelected,
    syncCollection,
    refreshVisible,
  } = useNoteScope()
  const { flushSave, applyServerNote, saveStatus } = useNoteSave()
  const { fail, attempt } = useNotices()
  const ui = useUiStore()
  const refs = storeToRefs(list)
  const { order } = storeToRefs(settings)
  let searchTimer: ReturnType<typeof setTimeout> | undefined

  const isAllNotes = computed(
    () =>
      !list.collection &&
      !list.pinnedOnly &&
      !list.unreadOnly &&
      !list.notebookId &&
      !list.tag &&
      !list.status,
  )

  const scopeTitle = computed(() => {
    if (list.collection === 'trash') return 'Trash'
    if (list.collection === 'templates') return 'Note Templates'
    if (list.pinnedOnly) return 'Pinned notes'
    if (list.unreadOnly) return 'Unread'
    const parts: string[] = []
    if (list.notebookId) parts.push(library.notebookName(list.notebookId))
    if (list.tag) parts.push(`# ${list.tag}`)
    if (list.status) parts.push(list.status)
    return parts.join(' · ') || 'All Notes'
  })

  const scopeStatusCounts = computed(() => statusCountsOf(workspaceNotes.value))
  const scopeTagCounts = computed(() => tagCountsOf(workspaceNotes.value))

  const selectedNote = computed(() => library.findNote(list.noteId))

  async function changeScope(change: () => void) {
    await flushSave()
    list.clearSelection()
    change()
    await attempt(refreshVisible)
  }

  const showScope = (apply: () => void) =>
    changeScope(() => {
      list.resetScope()
      apply()
    })

  function focusNote(id: string) {
    ui.rememberNote(id)
    if (ui.view === 'preview') ui.requestTitleFocus()
    else ui.requestEditorFocus()
  }

  async function openNote(id: string) {
    await showScope(() => {
      const note = library.findNote(id)
      if (note) leaveWorkspaceFor(note.notebookId)
    })
    list.noteId = id
    focusNote(id)
  }

  async function revealNote(id: string) {
    await flushSave()
    if (list.collection || !scopedNotes.value.some((note) => note.id === id))
      return false
    list.clearSelection()
    list.noteId = id
    focusNote(id)
    return true
  }

  async function selectNoteById(id: string) {
    await flushSave()
    list.noteId = id
  }

  function selectNote(id: string) {
    const acknowledge = list.noteId === id && library.findNote(id)?.agentUnread
    const saved = flushSave()
    list.clearSelection()
    list.noteId = id
    ui.rememberNote(id)
    if (acknowledge)
      void saved
        .then(() => {
          if (list.noteId === id && saveStatus.value !== 'failed')
            return markRead(id)
        })
        .catch(() => undefined)
  }

  function handleNoteSelect(id: string, event: MouseEvent) {
    list.selectionAnchor ??= list.noteId
    if (event.shiftKey && list.selectionAnchor) {
      if (
        list.extendSelection(
          id,
          scopedNotes.value.map((note) => note.id),
        )
      ) {
        void flushSave()
        return
      }
    }
    if (event.ctrlKey || event.metaKey) {
      if (list.toggleSelected(id)) void flushSave()
      return
    }
    selectNote(id)
  }

  async function markUnread(id: string, unread: boolean) {
    if (!library.findNote(id)) return
    await attempt(async () => {
      applyServerNote(await library.markUnread(id, unread))
      if (!unread) ui.notice = ''
    })
  }

  async function markRead(id: string) {
    if (!library.findNote(id)?.agentUnread) return
    await markUnread(id, false)
    await attempt(refreshVisible)
  }

  async function markAllRead() {
    const unread = workspaceNotes.value.filter((note) => note.agentUnread)
    for (const note of unread) {
      try {
        applyServerNote(await library.markUnread(note.id, false))
      } catch (error) {
        fail(error)
      }
    }
    await attempt(refreshVisible)
    ui.notify(unread.length ? 'Marked all as read.' : '')
  }

  function trailStepIndex(direction: -1 | 1) {
    for (
      let index = list.trailIndex + direction;
      index >= 0 && index < list.trail.length;
      index += direction
    ) {
      const id = list.trail[index]
      if (
        id !== list.noteId &&
        library.activeNotes.some((note) => note.id === id)
      )
        return index
    }
    return -1
  }

  function trackNote(id: string | null) {
    if (!id) return
    if (library.findNote(id)?.agentUnread)
      void markRead(id).catch(() => undefined)
    list.visit(id)
  }

  async function stepNote(direction: -1 | 1) {
    const index = trailStepIndex(direction)
    if (index < 0) return
    list.trailIndex = index
    list.followingTrail = true
    try {
      await openNote(list.trail[index])
    } finally {
      list.followingTrail = false
    }
  }

  function setSearch(value: string) {
    list.search = value
    clearTimeout(searchTimer)
    searchTimer = setTimeout(
      () => void refreshVisible().catch(fail),
      searchDelay,
    )
  }

  async function setOrder(next: NoteOrder) {
    await attempt(async () => {
      await settings.update({ order: next })
      await refreshVisible()
    })
  }

  const showNotebook = (id: string) =>
    showScope(() => {
      leaveWorkspaceFor(id)
      list.notebookId = id
    })

  return {
    ...refs,
    order,
    workspaceIds,
    workspaceNotes,
    scopeStatusCounts,
    scopeTagCounts,
    leaveWorkspaceFor,
    enterWorkspace: (id: string) =>
      changeScope(() => {
        list.resetScope()
        list.workspaceId = id
      }),
    leaveWorkspace: () => changeScope(() => (list.workspaceId = null)),
    scopedNotes,
    collectionItems,
    collectionSelected,
    isAllNotes,
    scopeTitle,
    selectedNote,
    syncCollection,
    refreshVisible: () => attempt(refreshVisible),
    resetScope: list.resetScope,
    clearSelection: list.clearSelection,
    toggleCollapsed: list.toggleCollapsed,
    changeScope,
    showAllNotes: () => showScope(() => undefined),
    showNotebook,
    openNotebook: showNotebook,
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
    openNote,
    revealNote,
    selectNoteById,
    selectNote,
    handleNoteSelect,
    selectAllVisible: () =>
      list.selectAll(scopedNotes.value.map((note) => note.id)),
    markUnread,
    markRead,
    markAllRead,
    trailStepIndex,
    trackNote,
    stepNote,
    setSearch,
    setOrder,
  }
}
