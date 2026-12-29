import type { CaptureContext } from './context'

export const revisionPreviewCapture = {
  names: ['revision-preview'],
  run: async ({ modal, noteId }: CaptureContext) => {
    return modal.open({ kind: 'revisionPreview', noteId, index: 0 })
  },
}
