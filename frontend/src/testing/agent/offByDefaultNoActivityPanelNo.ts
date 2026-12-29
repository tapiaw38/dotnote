import { q, qa, text } from './dom'
import type { AgentContext } from './context'

const name = 'off by default: no activity panel, no command'

export const offByDefaultNoActivityPanelNo = {
  name,
  run: async ({ library, gate, check, openPrefs }: AgentContext) => {
    await check(name, async () => {
      await openPrefs()
      return (
        (!q('#agentActivity') &&
          !q('#agentCommands') &&
          text('#enableAgent') === 'Enable bridge' &&
          qa('#agentBooks input').length === library.notebooks.length) ||
        'unexpected initial state'
      )
    })
    q('#agentMessage')?.scrollIntoView({ block: 'end' })
    await gate('prefs-off')
  },
}
