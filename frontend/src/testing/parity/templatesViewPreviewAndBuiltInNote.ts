import { q, text, click, until, byText } from './dom'
import type { ParityContext } from './context'

export const templatesViewPreviewAndBuiltInNote = {
  name: 'templates: view, preview and built-in note creation',
  run: async ({ firstLine }: ParityContext) => {
    click('#openTemplates')
    await until(() => text('#scopeTitle') === 'Note Templates')
    const empty =
      text('#collectionDetail h2') === 'Select a template to preview it'
    click(
      byText('.collection-item .note-item-title', 'Meeting notes')?.closest(
        'button',
      ),
    )
    const shown = await until(
      () => text('#collectionDetail h2') === 'Meeting notes',
    )
    click('.collection-actions .primary')
    const created = await until(
      () =>
        /^\d{4}-\d{2}-\d{2} - Meeting$/.test(
          q<HTMLInputElement>('#title')?.value ?? '',
        ) && firstLine() === '## Attendees',
    )
    return (
      (empty && shown && created) ||
      `${empty}/${shown}/${created}/${q<HTMLInputElement>('#title')?.value}`
    )
  },
}
