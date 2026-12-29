import { click } from './dom'

export const notebookCapture = {
  names: ['notebook'],
  run: async () => {
    return click('[aria-label="Note notebook"]')
  },
}
