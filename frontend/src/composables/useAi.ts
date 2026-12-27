import { storeToRefs } from 'pinia'
import { aiService } from '../services/ai/aiService'
import { useAiStore } from '../stores/aiStore'
import type { AiSaveInput } from '../types/ai'
import { errorMessage } from '../utils/errors'

export function useAi() {
  const store = useAiStore(aiService)()
  const { ai, busy, status, activeProvider, suggestionsOn, linkedContextOn } =
    storeToRefs(store)

  async function explain(task: () => Promise<void>) {
    try {
      await task()
    } catch (error) {
      store.status = errorMessage(error)
    }
  }

  return {
    ai,
    busy,
    status,
    activeProvider,
    suggestionsOn,
    linkedContextOn,
    load: () => explain(store.load),
    save: (input: AiSaveInput) => explain(() => store.save(input)),
    remove: (provider: string) => explain(() => store.remove(provider)),
    test: (provider: string) => explain(() => store.test(provider)),
    setSuggestions: (enabled: boolean) =>
      explain(() => store.setSuggestions(enabled)),
    setLinkedContext: (enabled: boolean) =>
      explain(() => store.setLinkedContext(enabled)),
    rewrite: aiService.rewrite,
    suggest: aiService.suggest,
    cancelSuggestion: aiService.cancelSuggestion,
  }
}
