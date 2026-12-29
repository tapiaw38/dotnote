import { wait, click, setValue } from './dom'
import type { CaptureContext } from './context'

export const flowCapture = {
  names: ['flow'],
  run: async ({ modal, library }: CaptureContext) => {
    const pause = () => wait(700)
    click('#openTrash')
    await pause()
    click('.collection-actions .primary')
    await pause()
    click('#openTemplates')
    await pause()
    click('.collection-item')
    await pause()
    click('.collection-actions .primary')
    await pause()
    modal.open({ kind: 'saveTemplate', noteId: library.noteId ?? '' })
    await pause()
    setValue('#templateName', 'Flow template')
    click('.workspace-actions .primary')
    await pause()
    modal.close()
    modal.open({
      kind: 'revisionPreview',
      noteId: library.allNotes.find((n) => n.revisions?.length)?.id ?? '',
      index: 0,
    })
    await pause()
    click('.workspace-actions .primary')
    await pause()
    click('#openTrash')
    await pause()
    click('.collection-actions .danger')
    await pause()
    click('.modal-footer .danger')
    return
  },
}
