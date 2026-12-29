import { uiStateService } from '../services/uiState/uiStateService'
import { createAgentContext } from './agent/context'
import { q, sleep, until } from './agent/dom'
import { firstLaunch, restored } from './agent/scenarios'

export async function runAgentScenario(restore: boolean) {
  const context = await createAgentContext()
  const { library, base, results } = context

  await until(() => Boolean(library.noteId && q('.cm-line')), 12000)
  await sleep(600)

  if (!restore) {
    for (const scenario of firstLaunch) await scenario.run(context)
    return
  }

  for (const scenario of restored) await scenario.run(context)
  await uiStateService.update({ agentReport: results } as never)
  await fetch(`${base}/done`, { method: 'POST', body: JSON.stringify(results) })
}
