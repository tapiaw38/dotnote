import { wait, setValue } from './dom'
import type { CaptureContext } from './context'

export const flow2Capture = {
  names: ['flow2'],
  run: async ({ modal }: CaptureContext) => {
    const pause = () => wait(600)
    const buttonByText = (text: string) =>
      [...document.querySelectorAll<HTMLElement>('dialog button')].find(
        (b) => b.textContent?.trim() === text,
      )
    const journal = [
      ...document.querySelectorAll<HTMLElement>('.book-row'),
    ].find((row) => row.textContent?.includes('Journal'))
    journal?.dispatchEvent(
      new MouseEvent('contextmenu', { bubbles: true, cancelable: true }),
    )
    await pause()
    buttonByText('Rename')?.click()
    await pause()
    setValue('#bookDialogName', 'Diary')
    document
      .querySelector<HTMLElement>('#bookDialog button[type=submit]')
      ?.click()
    await pause()
    const diary = [...document.querySelectorAll<HTMLElement>('.book-row')].find(
      (row) => row.textContent?.includes('Diary'),
    )
    diary?.dispatchEvent(
      new MouseEvent('contextmenu', { bubbles: true, cancelable: true }),
    )
    await pause()
    buttonByText('Import Markdown folder…')?.click()
    await pause()
    ;(window as unknown as { __dotnoteDialogs: string[] }).__dotnoteDialogs = [
      '/tmp/dotnote-import-src',
    ]
    buttonByText('Choose folder…')?.click()
    await wait(1200)
    diary?.dispatchEvent(
      new MouseEvent('contextmenu', { bubbles: true, cancelable: true }),
    )
    await pause()
    buttonByText('Enable sync…')?.click()
    await pause()
    ;(window as unknown as { __dotnoteDialogs: string[] }).__dotnoteDialogs = [
      '/tmp/dotnote-sync-src',
    ]
    buttonByText('Choose folder…')?.click()
    await wait(5000)
    const archive = [
      ...document.querySelectorAll<HTMLElement>('.book-row'),
    ].find((row) => row.textContent?.includes('Archive'))
    archive?.dispatchEvent(
      new MouseEvent('contextmenu', { bubbles: true, cancelable: true }),
    )
    await pause()
    buttonByText('Delete notebook…')?.click()
    await pause()
    buttonByText('Delete notebook')?.click()
    await pause()
    document
      .querySelector<HTMLElement>('.note-item')
      ?.dispatchEvent(
        new MouseEvent('contextmenu', { bubbles: true, cancelable: true }),
      )
    await pause()
    buttonByText('Duplicate')?.click()
    await pause()
    document
      .querySelector<HTMLElement>('.note-item')
      ?.dispatchEvent(
        new MouseEvent('contextmenu', { bubbles: true, cancelable: true }),
      )
    await pause()
    buttonByText('Export Markdown')?.click()
    await pause()
    ;(window as unknown as { __dotnoteDialogs: string[] }).__dotnoteDialogs = [
      '/tmp/dotnote-export-note.md',
    ]
    buttonByText('Choose destination…')?.click()
    await pause()
    modal.open({ kind: 'path', purpose: 'backupSave' })
    await pause()
    ;(window as unknown as { __dotnoteDialogs: string[] }).__dotnoteDialogs = [
      '/tmp/dotnote-backup-test.json',
    ]
    buttonByText('Choose destination…')?.click()
    await pause()
    modal.open({ kind: 'preferences', tab: 'editor' })
    await pause()
    const size = document.querySelector<HTMLInputElement>('#editorFontSize')
    if (size) {
      size.value = '17'
      size.dispatchEvent(new Event('change', { bubbles: true }))
    }
    await pause()
    return
  },
}
