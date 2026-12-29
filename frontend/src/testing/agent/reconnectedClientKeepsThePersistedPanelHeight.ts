import { q, text, until } from './dom'
import type { AgentContext } from './context'

const name = 'reconnected client keeps the persisted panel height'

export const reconnectedClientKeepsThePersistedPanelHeight = {
  name,
  run: async ({ agent, gate, check, closePrefs }: AgentContext) => {
    await check(name, async () => {
      await closePrefs()
      if (!(await until(() => text('#agentSummary') === '1 agent connected')))
        return text('#agentSummary')
      return (
        (agent.panel.expanded &&
          q('#agentToggle')?.getAttribute('aria-expanded') === 'true') ||
        'panel not expanded'
      )
    })
    await gate('panel-restored', { height: agent.panel.height })
  },
}
