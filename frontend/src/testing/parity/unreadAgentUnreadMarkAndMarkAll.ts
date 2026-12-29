import { q, until } from './dom'
import type { ParityContext } from './context'

export const unreadAgentUnreadMarkAndMarkAll = {
  name: 'unread: agent unread mark and mark all as read',
  run: async ({ library }: ParityContext) => {
    const note = library.selectedNote!
    await library.markUnread(note.id, true)
    const dot = await until(() =>
      Boolean(q(`[data-note="${note.id}"] .note-unread-dot`)),
    )
    await library.markAllRead()
    const cleared = await until(
      () => !library.allNotes.some((n) => n.agentUnread),
    )
    await library.showUnread()
    const empty = await until(() => library.scopedNotes.length === 0)
    await library.showAllNotes()
    return (dot && cleared && empty) || `${dot}/${cleared}/${empty}`
  },
}
