import { wait, click } from './dom'
import type { CaptureContext } from './context'

export const pickerCapture = {
  names: ['picker'],
  run: async ({ modal }: CaptureContext) => {
    modal.open({ kind: 'templatePicker' })
    await wait(500)
    return click('.template-picker-item')
  },
}
