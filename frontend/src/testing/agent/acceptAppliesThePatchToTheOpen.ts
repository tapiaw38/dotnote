import { q, until } from './dom'
import type { AgentContext } from './context'

const name = 'accept applies the patch to the open editor'

export const acceptAppliesThePatchToTheOpen = {
  name,
  run: async ({
    library,
    agent,
    gate,
    check,
    rowFor,
    acceptFirst,
  }: AgentContext) => {
    await check(name, async () => {
      await until(() => agent.agent.pending.length === 1)
      const result = await acceptFirst()
      if (result !== true) return result
      const edited = await until(() =>
        (q('.cm-content')?.textContent ?? '').includes('- [ ] Review ideas'),
      )
      return (
        (edited &&
          library.selectedNote?.title === 'Weekend project edited' &&
          rowFor('Weekend project edited')?.classList.contains(
            'agent-write',
          ) === true) ||
        `${edited} ${library.selectedNote?.title}`
      )
    })
    await gate('accepted')
    await gate('propose3')
  },
}
