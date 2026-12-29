import { q, text, click, until, buttonByText } from './dom'
import type { AgentContext } from './context'

const name = 'rejecting returns to the queue'

export const rejectingReturnsToTheQueue = {
  name,
  run: async ({ gate, check }: AgentContext) => {
    await check(name, async () => {
      click(buttonByText('Reject'))
      const back = await until(
        () => text('#workspaceTitle') === 'Agent proposals',
      )
      return (
        (back && /No pending proposals/.test(text('#workspaceContent'))) ||
        text('#workspaceContent')
      )
    })
    click('#closeWorkspace')
    await until(() => !q('#workspaceDialog'))
    await gate('rejected')
    await gate('propose2')
  },
}
