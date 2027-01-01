import { defineStore } from 'pinia'
import type { AiService } from '../services/ai/aiService'
import type { AiSaveInput, AiState } from '../types/ai'

export const useAiStore = (aiService: AiService) =>
  defineStore('ai', {
    state: () => ({
      ai: {
        active: '',
        pending: '',
        suggestions: false,
        linkedContext: false,
        usageRemaining: '',
        usageReset: '',
        providers: [],
      } as AiState,
      busy: false,
      status: '',
    }),
    getters: {
      activeProvider: (state) =>
        state.ai.providers.find(
          (provider) => provider.id === state.ai.active,
        ) ?? null,
      suggestionsOn: (state) =>
        Boolean(state.ai.active && state.ai.suggestions),
      linkedContextOn: (state) =>
        Boolean(
          state.ai.active && state.ai.suggestions && state.ai.linkedContext,
        ),
    },
    actions: {
      async load() {
        this.ai = await aiService.state()
      },
      async run(task: () => Promise<void>) {
        if (this.busy) return
        this.busy = true
        this.status = ''
        try {
          await task()
        } finally {
          this.busy = false
        }
      },
      save(input: AiSaveInput) {
        return this.run(async () => {
          this.ai = await aiService.save(input)
          this.status = 'Connection saved. Test it before editing with AI.'
        })
      },
      remove(provider: string) {
        return this.run(async () => {
          this.ai = await aiService.remove(provider)
          this.status = 'Key removed from Dotnote.'
        })
      },
      test(provider: string) {
        return this.run(async () => {
          const name =
            this.ai.providers.find((item) => item.id === provider)?.name ??
            provider
          this.status = `Testing the saved ${name} connection without sending notes…`
          await aiService.test(provider)
          this.status = 'Connection successful. No notes were sent.'
        })
      },
      setSuggestions(enabled: boolean) {
        if (!enabled) {
          this.ai.suggestions = false
          this.ai.linkedContext = false
        }
        return this.run(async () => {
          this.ai = await aiService.setSuggestions(enabled)
          this.status = enabled
            ? 'Suggestions enabled for the active provider.'
            : 'Suggestions turned off.'
        })
      },
      setLinkedContext(enabled: boolean) {
        if (!enabled) this.ai.linkedContext = false
        return this.run(async () => {
          this.ai = await aiService.setLinkedContext(enabled)
          this.status = enabled
            ? 'Excerpts of linked notes will be sent with suggestions.'
            : 'Linked notes are no longer sent.'
        })
      },
    },
  })
