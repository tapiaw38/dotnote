import { until, press } from './dom'
import type { ParityContext } from './context'

export const notesCtrlDDuplicatesWithTitleSuffix = {
  name: 'notes: Ctrl+D duplicates with title suffix',
  run: async ({ library }: ParityContext) => {
    await library.openNote(library.activeNotes[0].id)
    const title = library.selectedNote!.title
    press(document, 'd', { ctrlKey: true })
    return until(() => library.selectedNote?.title === `${title} (copy)`)
  },
}
