import { reactive } from 'vue'
import { useLibrary } from '../composables/useLibrary'
import { useTemplates } from '../composables/useTemplates'
import { useNoteList } from '../composables/useNoteList'
import { uiStateService } from '../services/uiState/uiStateService'
import { useModalStore } from '../stores/modalStore'
import { wait } from './capture/dom'
import { captureScenarios } from './capture/scenarios'

async function run(name: string) {
  const modal = useModalStore()
  const library = reactive({
    ...useLibrary(),
    ...useTemplates(),
    ...useNoteList(),
  })
  await wait(1500)
  for (let tries = 0; tries < 40 && !library.noteId; tries++) await wait(250)
  const noteId = library.noteId ?? ''
  const scenario = captureScenarios.find((item) => item.names.includes(name))
  await scenario?.run({ name, modal, library, noteId })
}

export async function runCaptureHook() {
  if (import.meta.env.VITE_CAPTURE_HOOKS !== '1') return
  const state = (await uiStateService.get()) as { captureHook?: string }
  if (state.captureHook) await run(state.captureHook)
}
