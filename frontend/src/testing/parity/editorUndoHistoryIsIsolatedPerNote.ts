import { sleep, until, press } from './dom'
import type { ParityContext } from './context'

export const editorUndoHistoryIsIsolatedPerNote = {
  name: 'editor: undo history is isolated per note',
  run: async ({
    library,
    firstLine,
    cmContent,
    noteByTitle,
  }: ParityContext) => {
    const other = noteByTitle('Weekend project')!
    await library.openNote(other.id)
    await until(() => firstLine().startsWith('## A small plan'))
    press(cmContent(), 'z', { ctrlKey: true })
    await sleep(300)
    return firstLine().startsWith('## A small plan') || firstLine()
  },
}
