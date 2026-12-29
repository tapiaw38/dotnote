import type { CaptureContext } from './context'

export const notebookNameCapture = {
  names: ['notebook-name'],
  run: async ({ modal }: CaptureContext) => {
    return modal.open({ kind: 'notebookName', parentId: null })
  },
}
