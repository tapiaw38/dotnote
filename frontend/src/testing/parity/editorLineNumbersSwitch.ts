import { q, until } from './dom'
import type { ParityContext } from './context'

export const editorLineNumbersSwitch = {
  name: 'editor: line numbers switch',
  run: async ({ editor }: ParityContext) => {
    editor.setLineNumbers(true)
    const shown = await until(() => Boolean(q('.cm-lineNumbers')))
    editor.setLineNumbers(false)
    const hidden = await until(() => !q('.cm-lineNumbers'))
    return (shown && hidden) || `${shown}/${hidden}`
  },
}
