import { defineStore } from 'pinia'
import { ref } from 'vue'
import type { SettingsService } from '../services/settings/settingsService'
import type { EditorSettings, ShortcutBinding } from '../types/editor'
import type { NoteOrder } from '../types/library'
import type { Onboarding, WorkspaceSettings } from '../types/settings'
import { defaultFontFamily } from '../utils/editorTypography'

const defaults: EditorSettings = {
  fontSize: 13,
  previewFontSize: 15,
  fontFamily: defaultFontFamily,
  fontWeight: 'normal',
  lineHeight: 1.5,
  wrap: true,
  wrapMode: 'unwrap-at-cursor',
  vimMode: false,
  vimRelativeLineNumbers: false,
  vimSystemClipboard: true,
  vimMappings: '',
  pdfPageSize: 'A4',
  spellcheck: true,
  highlightActiveLine: false,
  cursorScrollMargin: 0,
  cursorStyle: 'block',
  statusBars: false,
  inlineImageWidgets: true,
  hideTableToolbar: false,
  hideAgentChanges: false,
}

export const useSettingsStore = (service: SettingsService) =>
  defineStore('settings', () => {
    const settings = ref<EditorSettings>({ ...defaults })
    const order = ref<NoteOrder>('updated-desc')
    const defaultNotebook = ref<string | null>(null)
    const shortcuts = ref<Record<string, ShortcutBinding>>({})
    const guideHidden = ref(false)
    const guideCompleted = ref<string[]>([])
    let chain: Promise<unknown> = Promise.resolve()

    function apply(next: WorkspaceSettings) {
      const {
        order: nextOrder,
        defaultNotebook: nextNotebook,
        shortcuts: nextShortcuts,
        ...editor
      } = next
      settings.value = editor
      order.value = nextOrder
      defaultNotebook.value = nextNotebook
      shortcuts.value = nextShortcuts
    }

    function applyOnboarding(next: Onboarding) {
      guideHidden.value = next.hidden
      guideCompleted.value = next.completed
    }

    async function load() {
      apply(await service.get())
    }

    function update(patch: Partial<WorkspaceSettings>) {
      const run = chain.then(async () => apply(await service.update(patch)))
      chain = run.catch(() => undefined)
      return run
    }

    async function loadOnboarding() {
      applyOnboarding(await service.onboarding())
    }

    async function setGuideHidden(hidden: boolean) {
      guideHidden.value = hidden
      applyOnboarding(await service.updateOnboarding(hidden))
    }

    async function completeGoal(goal: string) {
      if (guideCompleted.value.includes(goal)) return
      applyOnboarding(await service.updateOnboarding(null, goal))
    }

    return {
      settings,
      order,
      defaultNotebook,
      shortcuts,
      guideHidden,
      guideCompleted,
      load,
      update,
      loadOnboarding,
      setGuideHidden,
      completeGoal,
    }
  })
