import type { CaptureContext } from './context'

export const saveTemplateCapture = {
  names: ['save-template'],
  run: async ({ modal, noteId }: CaptureContext) => {
    return modal.open({ kind: 'saveTemplate', noteId })
  },
}
