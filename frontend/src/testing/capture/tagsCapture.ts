import { setValue } from './dom'

export const tagsCapture = {
  names: ['tags'],
  run: async () => {
    return setValue('#noteTags', 'id')
  },
}
