import { sleep } from './dom'
import type { AgentContext } from './context'

const name = 'pointer drag resizes the panel'

export const pointerDragResizesThePanel = {
  name,
  run: async ({ agent, gate, check }: AgentContext) => {
    await check(name, async () => {
      await sleep(900)
      return agent.panel.height > 228 || `height ${agent.panel.height}`
    })
    await gate('restart', { height: agent.panel.height })
  },
}
