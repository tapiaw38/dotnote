import { wait, setValue } from './dom'
import type { CaptureContext } from './context'

export const quickCapture = {
  names: ['quick'],
  run: async ({ modal }: CaptureContext) => {
    modal.openQuick()
    await wait(400)
    return setValue('#quickQuery', 'dra')
  },
}
