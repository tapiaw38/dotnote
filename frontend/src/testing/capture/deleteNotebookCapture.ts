import type { CaptureContext } from './context'

export const deleteNotebookCapture = {
  names: ['delete-notebook'],
  run: async ({ modal, library }: CaptureContext) => {
    return modal.open({
      kind: 'deleteNotebook',
      notebookId: library.notebooks[0]?.id ?? '',
    })
  },
}
