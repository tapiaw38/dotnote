import { until } from './dom'
import type { ParityContext } from './context'

export const dragDroppingANoteOnTheEditor = {
  name: 'drag: dropping a note on the editor inserts a link',
  run: async ({ library, cmContent }: ParityContext) => {
    const target = library.activeNotes.find(
      (note) => note.id !== library.noteId,
    )!
    const data = new DataTransfer()
    data.setData('application/x-dotnote-note', target.id)
    const box = cmContent().getBoundingClientRect()
    cmContent().dispatchEvent(
      new DragEvent('drop', {
        dataTransfer: data,
        bubbles: true,
        cancelable: true,
        clientX: box.left + 10,
        clientY: box.top + 4,
      }),
    )
    return until(() =>
      (library.selectedNote?.body ?? '').includes(`(dotnote:${target.id})`),
    )
  },
}
