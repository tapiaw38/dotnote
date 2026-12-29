import { q, qa, text, click, until } from './dom'
import type { ParityContext } from './context'

export const workspaceFooterMenuAndPinnedNotesList = {
  name: 'workspace: footer menu and Pinned notes list',
  run: async ({ library }: ParityContext) => {
    click('#openSidebarMenu')
    await until(() => Boolean(q('#sidebarMenu')))
    click('#pinnedNotes')
    const ok = await until(
      () =>
        text('#scopeTitle') === 'Pinned notes' &&
        qa('#noteList .note-item').length ===
          library.activeNotes.filter((note) => note.pinned).length,
    )
    click('#allNotes')
    return ok
  },
}
