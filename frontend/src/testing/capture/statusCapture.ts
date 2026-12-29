import { click } from './dom'

export const statusCapture = {
  names: ['status'],
  run: async () => {
    return click('[aria-label="Note status"]')
  },
}
