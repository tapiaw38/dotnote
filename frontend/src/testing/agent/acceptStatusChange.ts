import { q, text, click, until } from './dom'
import type { AgentContext } from './context'

const name = 'accept status change'

export const acceptStatusChange = {
  name,
  run: async ({
    library,
    agent,
    gate,
    check,
    openQueue,
    acceptFirst,
  }: AgentContext) => {
    await check(name, async () => {
      await until(() => agent.agent.pending.length === 1)
      const queue = await openQueue()
      const listed = text('#workspaceContent')
      click('#closeWorkspace')
      await until(() => !q('#workspaceDialog'))
      const result = await acceptFirst()
      if (result !== true) return result
      const note = library.allNotes.find(
        (item) => item.title === 'Weekend project edited',
      )
      return (
        (queue &&
          listed.includes('Change status') &&
          note?.status === 'Completed') ||
        `${listed} ${note?.status}`
      )
    })
    await gate('accepted4')
  },
}
