import type { useLibraryStore } from '../../stores/libraryStore'
import type { useNoteScope } from '../useNoteScope'
import type { useNoteSave } from '../useNoteSave'
import type { useNotices } from '../useNotices'
import type { useUiStore } from '../../stores/uiStore'

type Deps = {
  library: ReturnType<ReturnType<typeof useLibraryStore>>
  scope: ReturnType<typeof useNoteScope>
  noteSave: ReturnType<typeof useNoteSave>
  notices: ReturnType<typeof useNotices>
  ui: ReturnType<typeof useUiStore>
}

export function useUnreadNotes(deps: Deps) {
  const { library, scope, noteSave, notices, ui } = deps
  const { workspaceNotes, refreshVisible } = scope
  const { applyServerNote } = noteSave
  const { fail, attempt } = notices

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

  return {
    markUnread,
    markRead,
    markAllRead,
  }
}
