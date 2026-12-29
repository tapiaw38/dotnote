import { sleep, q, text, until, setValue, press } from './dom'
import type { ParityContext } from './context'

export const previewMathSwatchesAndFindWorkIn = {
  name: 'preview: math, swatches and find work in the rendered preview',
  run: async ({ library, ui }: ParityContext) => {
    await library.showAllNotes()
    const note = library.activeNotes[0]
    await library.openNote(note.id)
    await library.editBody(
      note.id,
      '$x^2$ and `#65cfb2` and `#include`\n\n$$ E = mc^2 $$\n\n```\nretryCount\n```\n\nretryCount',
    )
    ui.requestEditorReload()
    ui.view = 'preview'
    await until(() => Boolean(q('#preview .katex')), 8000)
    const swatch = Boolean(q('#preview .color-swatch'))
    await until(() => Boolean(q('#preview pre code')))
    const preview = q<HTMLElement>('#preview')!
    preview.focus()
    press(preview, 'f', { ctrlKey: true })
    await until(() => Boolean(q('#previewFindInput')))
    setValue('#previewFindInput', 'retryCount')
    await sleep(250)
    const counted = await until(
      () => text('.preview-find-count').trim() === '1/2',
    )
    press(q('#previewFindInput')!, 'Enter')
    const next = await until(
      () => text('.preview-find-count').trim() === '2/2',
      1500,
    )
    press(q('#previewFindInput')!, 'Escape')
    const closed = await until(() => !q('#previewFindInput'), 1500)
    ui.view = 'edit'
    await library.openNote(note.id)
    return (
      (swatch && counted && next && closed) ||
      `${swatch}/${counted}/${next}/${closed} count=${text('.preview-find-count')}`
    )
  },
}
