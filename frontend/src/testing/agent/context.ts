import { reactive } from 'vue'
import { useAgent } from '../../composables/useAgent'
import { useLibrary } from '../../composables/useLibrary'
import { useNoteList } from '../../composables/useNoteList'
import { useNoteSave } from '../../composables/useNoteSave'
import { uiStateService } from '../../services/uiState/uiStateService'
import { useModalStore } from '../../stores/modalStore'
import { errorMessage } from '../../utils/errors'
import { panelActions } from './panelActions'

export async function createAgentContext() {
  const library = reactive({
    ...useLibrary(),
    ...useNoteList(),
    ...useNoteSave(),
  })
  const modal = useModalStore()
  const agent = reactive(useAgent())
  const settings = (await uiStateService.get()) as { agentGate?: string }
  const base = settings.agentGate ?? ''
  const results: Record<string, string> = {}

  const gate = async (name: string, data: unknown = {}) => {
    const response = await fetch(`${base}/gate/${name}`, {
      method: 'POST',
      body: JSON.stringify({ results, data }),
    })
    return (await response.json()) as Record<string, unknown>
  }
  const check = async (name: string, fn: () => Promise<boolean | string>) => {
    try {
      const value = await fn()
      results[name] = value === true ? 'OK' : `FAIL: ${value}`
    } catch (error) {
      results[name] = `FAIL: ${errorMessage(error)}`
    }
  }
  const panel = panelActions(modal)
  return { library, modal, agent, base, results, gate, check, ...panel }
}

export type AgentContext = Awaited<ReturnType<typeof createAgentContext>>
