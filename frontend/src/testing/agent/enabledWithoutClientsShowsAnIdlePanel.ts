import { q, text } from './dom'
import type { AgentContext } from './context'

const name = 'enabled without clients shows an idle panel'

export const enabledWithoutClientsShowsAnIdlePanel = {
  name,
  run: async ({ gate, check }: AgentContext) => {
    await check(
      name,
      async () =>
        (text('#agentSummary') === 'No agents connected' &&
          q('#agentToggle')?.getAttribute('aria-expanded') === 'false') ||
        text('#agentSummary'),
    )
    await gate('idle')
    await gate('connect')
  },
}
