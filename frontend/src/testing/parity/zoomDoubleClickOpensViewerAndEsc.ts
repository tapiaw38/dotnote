import { getEditorBridge } from '../../composables/useCommands'
import { q, until, press } from './dom'
import type { ParityContext } from './context'

export const zoomDoubleClickOpensViewerAndEsc = {
  name: 'zoom: double click opens viewer and Esc closes it',
  run: async ({ ui }: ParityContext) => {
    getEditorBridge()?.command('selectAll')
    getEditorBridge()?.insert(
      '```mermaid\ngraph TD\n  A[Alpha] --> B[Beta]\n```',
    )
    ui.view = 'preview'
    await until(() => Boolean(q('#preview .mermaid-diagram')), 12000)
    q('#preview .mermaid-diagram')!.dispatchEvent(
      new MouseEvent('dblclick', { bubbles: true, cancelable: true }),
    )
    const opened = await until(() => Boolean(q('.zoom-viewer')))
    press(document, 'Escape')
    const closed = await until(() => !q('.zoom-viewer'))
    ui.view = 'edit'
    return (opened && closed) || `${opened}/${closed}`
  },
}
