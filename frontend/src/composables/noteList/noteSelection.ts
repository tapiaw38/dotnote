import type { useLibraryStore } from '../../stores/libraryStore'
import type { useNoteListStore } from '../../stores/noteListStore'
import type { useNoteScope } from '../useNoteScope'
import type { useNoteSave } from '../useNoteSave'
import type { useScopeNavigation } from './scopeNavigation'
import type { useUnreadNotes } from './unreadNotes'
import type { useUiStore } from '../../stores/uiStore'

type Deps = {
  library: ReturnType<ReturnType<typeof useLibraryStore>>
  list: ReturnType<ReturnType<typeof useNoteListStore>>
  scope: ReturnType<typeof useNoteScope>
  noteSave: ReturnType<typeof useNoteSave>
  navigation: ReturnType<typeof useScopeNavigation>
  unread: ReturnType<typeof useUnreadNotes>
  ui: ReturnType<typeof useUiStore>
}

export function useNoteSelection(deps: Deps) {
  const { library, list, scope, noteSave, navigation, unread, ui } = deps
  const { leaveWorkspaceFor, scopedNotes } = scope
  const { flushSave, saveStatus } = noteSave
  const { showScope } = navigation
  const { markRead } = unread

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

  return {
    openNote,
    revealNote,
    selectNoteById,
    selectNote,
    handleNoteSelect,
    selectAllVisible: () =>
      list.selectAll(scopedNotes.value.map((note) => note.id)),
    trailStepIndex,
    trackNote,
    stepNote,
  }
}
