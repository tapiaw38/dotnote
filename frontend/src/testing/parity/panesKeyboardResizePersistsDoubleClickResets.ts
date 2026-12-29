import { uiStateService } from '../../services/uiState/uiStateService'
import { sleep, q, press } from './dom'

export const panesKeyboardResizePersistsDoubleClickResets = {
  name: 'panes: keyboard resize persists, double-click resets',
  run: async () => {
    const handle = q('#resizeSidebar')!
    const before = Number(handle.getAttribute('aria-valuenow'))
    press(handle, 'ArrowRight')
    await sleep(900)
    const after = Number(handle.getAttribute('aria-valuenow'))
    const saved = (await uiStateService.get()).sidebarWidth
    handle.dispatchEvent(new MouseEvent('dblclick', { bubbles: true }))
    await sleep(900)
    const reset = Number(handle.getAttribute('aria-valuenow'))
    return (
      (after === before + 8 && saved === after && reset === before) ||
      `${before}/${after}/${saved}/${reset}`
    )
  },
}
