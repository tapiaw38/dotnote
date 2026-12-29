import { click } from './dom'

export const sortCapture = {
  names: ['sort'],
  run: async () => {
    return click('#sortNote')
  },
}
