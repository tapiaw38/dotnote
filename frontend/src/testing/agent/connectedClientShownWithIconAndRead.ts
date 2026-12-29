import { q, qa, text, click, until } from './dom'
import type { AgentContext } from './context'

const name = 'connected client shown with icon and read activity'

export const connectedClientShownWithIconAndRead = {
  name,
  run: async ({ gate, check, rowFor }: AgentContext) => {
    await check(name, async () => {
      if (!(await until(() => text('#agentSummary') === '2 agents connected')))
        return text('#agentSummary')
      const icons = qa('#agentHeadIcons .agent-client-icon').length
      click('#agentToggle')
      await until(
        () => q('#agentToggle')?.getAttribute('aria-expanded') === 'true',
      )
      const titles = qa('.agent-session-title').map((item) =>
        item.textContent?.trim(),
      )
      const row = qa('.agent-event.agent-read').map((item) => item.textContent)
      const flashed =
        rowFor('Weekend project')?.classList.contains('agent-read')
      return (
        (icons === 2 &&
          titles.includes('MCP client · dotnote-agent-demo') &&
          titles.includes('Claude Code · notes-site') &&
          row.some((item) => item?.includes('Weekend project')) &&
          flashed === true) ||
        `${icons} ${titles} ${row} ${flashed}`
      )
    })
    await gate('activity')
    await gate('propose1')
  },
}
