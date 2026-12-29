import { q, until } from './dom'
import type { ParityContext } from './context'

export const aiProviderFieldsInPreferences = {
  name: 'ai: provider fields in Preferences',
  run: async ({ modal }: ParityContext) => {
    modal.open({ kind: 'preferences', tab: 'integrations' })
    return until(() =>
      Boolean(q('#aiModel') && q('#aiKey') && q('#aiSuggestions')),
    )
  },
}
