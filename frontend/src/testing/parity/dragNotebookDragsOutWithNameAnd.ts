import { q } from './dom'

export const dragNotebookDragsOutWithNameAnd = {
  name: 'drag: notebook drags out with name and ID as plain text',
  run: async () => {
    const data = new DataTransfer()
    q('.book-row')!.dispatchEvent(
      new DragEvent('dragstart', { dataTransfer: data, bubbles: true }),
    )
    const plain = data.getData('text/plain')
    return (
      (/^.+\([0-9a-f-]{36}\)$/.test(plain) &&
        !data.types.includes('text/uri-list') &&
        /^[0-9a-f-]{36}$/.test(
          data.getData('application/x-dotnote-notebook'),
        )) ||
      `${plain}|${data.types.join(',')}`
    )
  },
}
