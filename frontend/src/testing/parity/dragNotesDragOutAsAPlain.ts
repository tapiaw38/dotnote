import { q, qa } from './dom'

export const dragNotesDragOutAsAPlain = {
  name: 'drag: notes drag out as a plain-text Markdown link',
  run: async () => {
    const data = new DataTransfer()
    q('.note-item')!.dispatchEvent(
      new DragEvent('dragstart', { dataTransfer: data, bubbles: true }),
    )
    const value = data.getData('text/plain')
    return (
      (/^\[.+\]\(dotnote:[0-9a-f-]{36}\)$/.test(value) &&
        !data.types.includes('text/uri-list') &&
        Boolean(data.getData('application/x-dotnote-note')) &&
        qa('#noteList [draggable=true]').length ===
          qa('#noteList .note-item').length) ||
      value
    )
  },
}
