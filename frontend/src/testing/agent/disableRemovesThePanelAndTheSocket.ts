import { q, text, click, until } from './dom'
import type { AgentContext } from './context'

const name = 'disable removes the panel and the socket'

export const disableRemovesThePanelAndTheSocket = {
  name,
  run: async ({ gate, check, openPrefs, closePrefs }: AgentContext) => {
    await check(name, async () => {
      await openPrefs()
      click('#disableAgent')
      await until(() => text('#agentMessage') === 'Agent access disabled.')
      await closePrefs()
      return (
        (!q('#agentActivity') && text('#enableAgent') !== 'Update access') ||
        'panel still shown'
      )
    })
    await gate('disabled')
  },
}
