import { storeToRefs } from 'pinia'
import { settingsService } from '../services/settings/settingsService'
import { useSettingsStore } from '../stores/settingsStore'
import type { WorkspaceSettings } from '../types/settings'
import { errorMessage } from '../utils/errors'
import { useNotices } from './useNotices'

export function useSettings() {
  const store = useSettingsStore(settingsService)()
  const { fail } = useNotices()
  const refs = storeToRefs(store)

  const notify = (task: () => Promise<void>) => task().catch(fail)

  async function updateSettings(patch: Partial<WorkspaceSettings>) {
    try {
      await store.update(patch)
      return ''
    } catch (error) {
      return errorMessage(error)
    }
  }

  return {
    ...refs,
    updateSettings,
    loadSettings: () => notify(store.load),
    loadOnboarding: () => notify(store.loadOnboarding),
    setGuideHidden: (hidden: boolean) =>
      notify(() => store.setGuideHidden(hidden)),
    completeGoal: (goal: string) => notify(() => store.completeGoal(goal)),
  }
}
