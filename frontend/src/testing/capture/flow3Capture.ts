import type { CaptureContext } from './context'

export const flow3Capture = {
  names: ['flow3'],
  run: async ({ library }: CaptureContext) => {
    const cafe = library.notebooks.find((book) => book.name === 'Café Ideas')
    const projects = library.notebooks.find((book) => book.name === 'Projects')
    if (cafe && projects) await library.moveNotebook(cafe.id, projects.id)
    const idea = library.allTemplates.find(
      (item) => item.id === 'note:template:meeting-notes',
    )
    if (idea) await library.createNote(idea)
    return
  },
}
