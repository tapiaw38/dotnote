import { contextMenu } from './dom'

export const ctxNotebookCapture = {
  names: ['ctx-notebook'],
  run: async () => {
    return contextMenu('.book-row')
  },
}
