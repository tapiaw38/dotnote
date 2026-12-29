import { getEditorBridge } from '../../composables/useCommands'
import { text, style, until, press } from './dom'
import type { ParityContext } from './context'

export const previewCtrlPSplitViewRendersAt = {
  name: 'preview: Ctrl+P split view renders at 15px',
  run: async ({ cmContent }: ParityContext) => {
    getEditorBridge()?.command('selectAll')
    press(cmContent(), 'b', { ctrlKey: true })
    press(document, 'p', { ctrlKey: true })
    const strong = await until(() => text('#preview strong') === 'smoke')
    return (
      (strong && style('#preview').fontSize === '15px') ||
      `${strong}/${style('#preview').fontSize}`
    )
  },
}
