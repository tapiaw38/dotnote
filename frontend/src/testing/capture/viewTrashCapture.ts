import { click } from './dom'

export const viewTrashCapture = {
  names: ['view-trash'],
  run: async () => {
    return click('#openTrash')
  },
}
