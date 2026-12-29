import { q, qa, text, click, until, setValue } from './dom'
import type { ParityContext } from './context'

export const notesMultiSelectSummaryBulkTagAnd = {
  name: 'notes: multi-select summary, bulk tag and undo trash',
  run: async ({ library }: ParityContext) => {
    await library.showAllNotes()
    await until(() => qa('.note-item').length >= 3)
    const cards = qa('.note-item')
    click(cards[0])
    cards[1].dispatchEvent(
      new MouseEvent('click', { bubbles: true, ctrlKey: true }),
    )
    const summary = await until(
      () => text('#bulkSummary h2').trim() === '2 notes selected',
    )
    setValue('#bulkTag', 'bulk-tag')
    click('#bulkAddTag')
    const tagged = await until(
      () =>
        library.allNotes.filter((n) => n.tags?.includes('bulk-tag')).length ===
        2,
    )
    click('#bulkTrash')
    const trashed = await until(() => Boolean(q('#undoBulk')))
    click('#undoBulk')
    const restored = await until(
      () =>
        library.activeNotes.filter((n) => n.tags?.includes('bulk-tag'))
          .length === 2,
    )
    library.clearSelection()
    return (
      (summary && tagged && trashed && restored) ||
      `${summary}/${tagged}/${trashed}/${restored}`
    )
  },
}
