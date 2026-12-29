import { wait, click } from './dom'

export const viewTemplatesCapture = {
  names: ['view-templates'],
  run: async () => {
    click('#openTemplates')
    await wait(500)
    return click('.collection-item')
  },
}
