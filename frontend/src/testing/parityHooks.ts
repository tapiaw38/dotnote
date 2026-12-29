import { uiStateService } from '../services/uiState/uiStateService'
import { errorMessage } from '../utils/errors'
import { createParityContext } from './parity/context'
import { q, sleep, until } from './parity/dom'
import { parityScenarios } from './parity/scenarios'

export async function runParity() {
  const context = createParityContext()
  const { library, modal } = context
  const results: Record<string, string> = {}

  const only = ((await uiStateService.get()) as { parityOnly?: string })
    .parityOnly
  const check = async (name: string, fn: () => Promise<boolean | string>) => {
    if (only && !only.split('|').some((part) => name.includes(part))) return
    try {
      const value = await fn()
      results[name] = value === true ? 'OK' : `FAIL: ${value}`
    } catch (error) {
      results[name] = `FAIL: ${errorMessage(error)}`
    }
    modal.close()
    modal.closeQuick()
    await sleep(150)
  }

  await until(() => Boolean(library.noteId && q('.cm-line')), 10000)

  for (const scenario of parityScenarios)
    await check(scenario.name, () => scenario.run(context))
  await uiStateService.update({ parityReport: results } as never)
  return results
}
