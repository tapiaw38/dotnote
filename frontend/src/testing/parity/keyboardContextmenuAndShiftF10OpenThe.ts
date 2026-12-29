import { sleep, q, text, until, press, byText } from './dom'
import type { ParityContext } from './context'

export const keyboardContextmenuAndShiftF10OpenThe = {
  name: 'keyboard: ContextMenu and Shift+F10 open the item menus',
  run: async ({ modal }: ParityContext) => {
    const noteButton = q('.note-item')!
    press(noteButton, 'ContextMenu')
    const note = await until(
      () =>
        text('#workspaceTitle').length > 0 &&
        Boolean(byText('#workspaceContent button', 'Move to Trash')),
    )
    modal.close()
    await sleep(200)
    const bookButton = q('.book-row .book-select')!
    press(bookButton, 'F10', { shiftKey: true })
    const book = await until(() =>
      Boolean(byText('#workspaceContent button', 'Delete notebook…')),
    )
    return (note && book) || `${note}/${book}`
  },
}
