import { sleep, q, qa, text, click, until, setValue, byText } from './dom'
import type { ParityContext } from './context'

export const notebooksIconPathAndStarterTemplate = {
  name: 'notebooks: icon, path and starter template',
  run: async ({ library, modal }: ParityContext) => {
    await library.showAllNotes()
    const book = library.notebooks[0]
    await library.setNotebookIcon(book.id, '📚')
    const icon = await until(() => text('#notebooks').includes('📚'))
    setValue('#search', '-zzzz')
    await sleep(250)
    setValue('#search', 'status:Active')
    await sleep(250)
    const hasPath = qa('.note-item-book').some(
      (el) =>
        text('.note-item-book').includes('›') || el.textContent?.includes('›'),
    )
    setValue('#search', '')
    await sleep(250)
    modal.open({ kind: 'notebookName', parentId: null })
    await until(() => Boolean(q('#notebookTemplate')))
    const select = q<HTMLSelectElement>('#notebookTemplate')!
    select.value = 'notebook:knowledge-base'
    select.dispatchEvent(new Event('change', { bubbles: true }))
    click(
      byText('#settingsDialog button, .modal-footer button, button', 'Save'),
    )
    await sleep(400)
    modal.close()
    const created = await until(
      () =>
        library.notebooks.some((b) => b.name === 'Knowledge base') &&
        library.activeNotes.some((n) => n.title === 'Inbox note'),
    )
    return (icon && hasPath && created) || `${icon}/${hasPath}/${created}`
  },
}
