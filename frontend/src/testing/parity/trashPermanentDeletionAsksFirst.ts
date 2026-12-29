import { text, click, until } from './dom'
import type { ParityContext } from './context'

export const trashPermanentDeletionAsksFirst = {
  name: 'trash: permanent deletion asks first',
  run: async ({ library, run, noteByTitle }: ParityContext) => {
    await library.openNote(noteByTitle('Weekend project')!.id)
    await run('trashNote')
    await until(() => Number(text('#trashCount')) > 0)
    click('#openTrash')
    await until(() => text('#scopeTitle') === 'Trash')
    const before = Number(text('#trashCount'))
    click('.collection-actions .danger')
    const asked = await until(
      () => text('#workspaceTitle') === 'Delete permanently?',
    )
    click('.modal-footer .danger')
    const gone = await until(() => Number(text('#trashCount')) === before - 1)
    click('#allNotes')
    return (asked && gone) || `${asked}/${gone}`
  },
}
