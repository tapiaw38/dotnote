import { q } from './dom'

export const editorStartsWithoutGutterOrActiveLine = {
  name: 'editor: starts without gutter or active line',
  run: async () => !q('.cm-lineNumbers') && !q('.cm-activeLine'),
}
