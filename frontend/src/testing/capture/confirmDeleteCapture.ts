import { wait, click } from './dom'

export const confirmDeleteCapture = {
  names: ['confirm-delete'],
  run: async () => {
    click('#openTrash')
    await wait(500)
    return click('.collection-actions .danger')
  },
}
