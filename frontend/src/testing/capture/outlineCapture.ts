import type { CaptureContext } from './context'

export const outlineCapture = {
  names: ['outline'],
  run: async ({ modal, noteId }: CaptureContext) => {
    return modal.open({ kind: 'outline', noteId })
  },
}
