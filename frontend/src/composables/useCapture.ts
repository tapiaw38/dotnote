import { ref } from 'vue'
import { captureService } from '../services/capture/captureService'
import { errorMessage } from '../utils/errors'

export function useCapture() {
  const notebook = ref('')
  const status = ref('')

  async function attempt(task: () => Promise<unknown>) {
    try {
      await task()
    } catch (error) {
      status.value = errorMessage(error)
    }
  }

  async function loadContext() {
    try {
      const { notebookId } = await captureService.context()
      notebook.value = notebookId ? 'Selected notebook' : 'Default notebook'
    } catch {
      notebook.value = ''
    }
  }

  return {
    notebook,
    status,
    loadContext,
    sync: (title: string, body: string) =>
      attempt(() => captureService.sync(title, body)),
    close: () => attempt(() => captureService.close()),
    discard: () => attempt(() => captureService.closeWithoutSaving()),
  }
}
