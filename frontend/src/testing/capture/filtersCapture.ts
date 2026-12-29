import { click } from './dom'

export const filtersCapture = {
  names: ['filters'],
  run: async () => {
    return click('#openListFilters')
  },
}
