import type { EditorCallbacks } from './editor.types'
import { parseAppEx } from './vimEx'

export function createVimExHandler(
  enabled: () => boolean,
  vimEx: EditorCallbacks['vimEx'],
) {
  return (event: KeyboardEvent) => {
    if (
      !enabled() ||
      event.key !== 'Enter' ||
      !(event.target instanceof HTMLInputElement) ||
      !event.target.closest('.cm-vim-panel')
    )
      return
    const panel = event.target.closest('.cm-vim-panel')
    if (!panel?.textContent?.startsWith(':')) return
    const match = parseAppEx(event.target.value)
    if (!match) return
    event.preventDefault()
    event.stopImmediatePropagation()
    event.target.dispatchEvent(
      new KeyboardEvent('keydown', {
        key: 'Escape',
        bubbles: true,
        cancelable: true,
      }),
    )
    vimEx?.(match.command, match.args)
  }
}
