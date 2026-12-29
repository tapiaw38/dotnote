import type { CaptureContext } from './context'

export const agentsCapture = {
  names: ['agents', 'agents-restore'],
  run: async ({ name }: CaptureContext) => {
    const { runAgentScenario } = await import('../agentHooks')
    await runAgentScenario(name === 'agents-restore')
    return
  },
}
