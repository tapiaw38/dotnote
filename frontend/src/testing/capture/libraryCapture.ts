import type { CaptureContext } from './context'

export const libraryCapture = {
  names: ['library'],
  run: async ({ modal }: CaptureContext) => {
    return modal.open({ kind: 'library' })
  },
}
