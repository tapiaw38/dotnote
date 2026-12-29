import { contextMenu } from './dom'

export const ctxNoteCapture = {
  names: ['ctx-note'],
  run: async () => {
    return contextMenu('.note-item')
  },
}
