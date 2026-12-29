import { getEditorBridge } from '../../composables/useCommands'
import { until, press } from './dom'
import type { ParityContext } from './context'

export const editorTypingCtrlBAndCtrlZ = {
  name: 'editor: typing, Ctrl+B and Ctrl+Z',
  run: async ({ firstLine, cmContent }: ParityContext) => {
    getEditorBridge()?.insert('smoke')
    await until(() => firstLine() === 'smoke')
    getEditorBridge()?.command('selectAll')
    press(cmContent(), 'b', { ctrlKey: true })
    const bold = await until(() => firstLine() === '**smoke**')
    press(cmContent(), 'z', { ctrlKey: true })
    const undone = await until(() => firstLine() === 'smoke')
    return (bold && undone) || `${bold}/${undone}`
  },
}
