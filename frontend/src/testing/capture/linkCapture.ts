import type { CaptureContext } from './context'

export const linkCapture = {
  names: ['link'],
  run: async ({ modal, noteId }: CaptureContext) => {
    return modal.open({ kind: 'linkPicker', noteId })
  },
}
