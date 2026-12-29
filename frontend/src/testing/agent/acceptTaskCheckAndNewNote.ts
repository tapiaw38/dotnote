import { sleep, until } from './dom'
import type { AgentContext } from './context'

const name = 'accept task check and new note'

export const acceptTaskCheckAndNewNote = {
  name,
  run: async ({ library, agent, gate, check, acceptFirst }: AgentContext) => {
    await check(name, async () => {
      await until(() => agent.agent.pending.length === 2)
      await gate('queue2')
      for (let count = 0; count < 2; count++) {
        const result = await acceptFirst()
        if (result !== true) return result
        await sleep(300)
      }
      return (
        (agent.agent.pending.length === 0 &&
          Boolean(
            library.allNotes.find((note) => note.title === 'Agent note'),
          )) ||
        'pending left'
      )
    })
    await gate('accepted3')
    await gate('propose4')
  },
}
