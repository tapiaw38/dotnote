import { getEditorBridge } from '../../composables/useCommands'
import { text, until } from './dom'
import type { ParityContext } from './context'

export const aiNoProviderShowsHowToConnect = {
  name: 'ai: no provider shows how to connect one',
  run: async ({ run }: ParityContext) => {
    getEditorBridge()?.command('selectAll')
    await run('inlineAi')
    return until(
      () =>
        text('#workspaceTitle') === 'Edit with AI' &&
        text('#workspaceContent').includes('Connect an AI provider'),
    )
  },
}
