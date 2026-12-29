import { uiStateService } from '../../services/uiState/uiStateService'
import { sleep, q, click } from './dom'
import type { AgentContext } from './context'

const name = 'panel resizes with the keyboard and persists'

export const panelResizesWithTheKeyboardAndPersists = {
  name,
  run: async ({ agent, gate, check }: AgentContext) => {
    await check(name, async () => {
      const separator = q('#agentResize')
      const before = agent.panel.height
      separator?.focus()
      for (let step = 0; step < 3; step++)
        separator?.dispatchEvent(
          new KeyboardEvent('keydown', { key: 'ArrowUp', bubbles: true }),
        )
      await sleep(900)
      const persisted = (await uiStateService.get()) as {
        agentPanel?: { expanded: boolean; height: number }
      }
      return (
        (agent.panel.height === before + 48 &&
          persisted.agentPanel?.height === before + 48) ||
        `${before} -> ${agent.panel.height} / ${JSON.stringify(persisted.agentPanel)}`
      )
    })
    if (q('#agentToggle')?.getAttribute('aria-expanded') !== 'true') {
      click('#agentToggle')
      await sleep(300)
    }
    const rect = q('#agentResize')?.getBoundingClientRect()
    await gate('resize', {
      x: (rect?.left ?? 0) + (rect?.width ?? 0) / 2,
      y: (rect?.top ?? 0) + (rect?.height ?? 0) / 2,
      height: agent.panel.height,
      ratio: window.devicePixelRatio,
    })
  },
}
