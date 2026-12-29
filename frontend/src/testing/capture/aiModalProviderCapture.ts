import { getEditorBridge } from '../../composables/useCommands'
import { run2 } from './dom'

export const aiModalProviderCapture = {
  names: ['ai-modal-provider'],
  run: async () => {
    const { useAi } = await import('../../composables/useAi')
    await useAi().save({
      provider: '__new__',
      name: 'Mock',
      url: 'http://127.0.0.1:8777/v1',
      auth: 'bearer',
      model: 'gpt-mock',
      fastModel: 'gpt-fast',
      key: 'fake-key',
    })
    getEditorBridge()?.command('selectAll')
    return void (await run2('inlineAi'))
  },
}
