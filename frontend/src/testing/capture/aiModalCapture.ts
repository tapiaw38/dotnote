import { getEditorBridge } from '../../composables/useCommands'
import { run2 } from './dom'

export const aiModalCapture = {
  names: ['ai-modal'],
  run: async () => {
    getEditorBridge()?.command('selectAll')
    return void (await run2('inlineAi'))
  },
}
