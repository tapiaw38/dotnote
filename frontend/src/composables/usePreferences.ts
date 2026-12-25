import { reactive } from 'vue'
import { useUiStore } from '../stores/uiStore'
import type { WorkspaceSettings } from '../types/settings'
import { useEditorSettings } from './useEditorSettings'

export function usePreferences() {
  const editor = reactive(useEditorSettings())
  const ui = useUiStore()

  async function commit(patch: Partial<WorkspaceSettings>) {
    const error = await editor.updateSettings(patch)
    ui.prefsMessage = error || 'Saved.'
    return !error
  }

  return { editor, commit }
}
