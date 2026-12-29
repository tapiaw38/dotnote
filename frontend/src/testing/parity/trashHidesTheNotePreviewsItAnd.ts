import { q, qa, text, click, until } from './dom'
import type { ParityContext } from './context'

export const trashHidesTheNotePreviewsItAnd = {
  name: 'trash: hides the note, previews it and restores it',
  run: async ({ library, run, noteByTitle }: ParityContext) => {
    await library.openNote(noteByTitle('Weekend project')!.id)
    const before = Number(text('#trashCount'))
    await run('trashNote')
    const hidden = await until(
      () =>
        Number(text('#trashCount')) === before + 1 &&
        !qa('.note-item-title').some((item) =>
          item.textContent?.includes('Weekend project'),
        ),
    )
    click('#openTrash')
    const view = await until(
      () =>
        text('#scopeTitle') === 'Trash' &&
        text('#collectionDetail h2') === 'Weekend project',
    )
    click('.collection-actions .primary')
    const restored = await until(
      () =>
        q<HTMLInputElement>('#title')?.value === 'Weekend project' &&
        Number(text('#trashCount')) === before,
    )
    return (hidden && view && restored) || `${hidden}/${view}/${restored}`
  },
}
