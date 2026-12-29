import type { CaptureContext } from './context'

export const revisionsCapture = {
  names: ['revisions'],
  run: async ({ modal, noteId }: CaptureContext) => {
    return modal.open({ kind: 'revisions', noteId })
  },
}
