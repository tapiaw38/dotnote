import type { AiState, AiSaveInput } from '../../types/ai'
import {
  CancelSuggestion,
  Get,
  Remove,
  Rewrite,
  Save,
  SetLinkedContext,
  SetSuggestions,
  Suggest,
  Test,
} from '../../../wailsjs/go/wailsadapter/AIAPI'
import { wailsadapter } from '../../../wailsjs/go/models'
import type { SuggestionContext } from '../../editor/editor.types'

type RawState = Awaited<ReturnType<typeof Get>>['data']

const toState = (value: RawState | null | undefined): AiState => {
  const raw = value ?? ({} as RawState)
  return {
    active: raw.active ?? '',
    pending: raw.pending ?? '',
    suggestions: raw.suggestions === true,
    linkedContext: raw.linkedContext === true,
    usageRemaining: raw.usageRemaining ?? '',
    usageReset: raw.usageReset ?? '',
    providers: (raw.providers ?? []).map((provider) => ({
      id: provider.id,
      name: provider.name,
      model: provider.model,
      fastModel: provider.fastModel,
      url: provider.url ?? '',
      auth: provider.auth ?? 'bearer',
      custom: provider.custom === true,
      configured: provider.configured,
    })),
  }
}

export const aiService = {
  async state() {
    return toState((await Get())?.data)
  },
  async save(input: AiSaveInput) {
    return toState(
      (await Save(wailsadapter.SaveAIProviderRequest.createFrom(input))).data,
    )
  },
  async remove(provider: string) {
    return toState((await Remove({ id: provider })).data)
  },
  async setSuggestions(enabled: boolean) {
    return toState((await SetSuggestions({ enabled })).data)
  },
  async setLinkedContext(enabled: boolean) {
    return toState((await SetLinkedContext({ enabled })).data)
  },
  test: (provider: string) => Test({ id: provider }),
  rewrite: async (provider: string, instruction: string, selection: string) =>
    (await Rewrite({ provider, instruction, selection })).data,
  suggest: async (context: SuggestionContext) =>
    (await Suggest(wailsadapter.SuggestRequest.createFrom(context))).data,
  cancelSuggestion: (id?: string) => CancelSuggestion({ id: id ?? '' }),
}

export type AiService = typeof aiService
