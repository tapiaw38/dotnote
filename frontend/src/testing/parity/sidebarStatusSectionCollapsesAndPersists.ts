import { uiStateService } from '../../services/uiState/uiStateService'
import { sleep, q, click } from './dom'

export const sidebarStatusSectionCollapsesAndPersists = {
  name: 'sidebar: status section collapses and persists',
  run: async () => {
    click('#toggleStatuses')
    await sleep(900)
    const hidden = getComputedStyle(q('#statuses')!).display === 'none'
    const saved = (await uiStateService.get()).statusesOpen
    click('#toggleStatuses')
    return (hidden && saved === false) || `${hidden}/${saved}`
  },
}
