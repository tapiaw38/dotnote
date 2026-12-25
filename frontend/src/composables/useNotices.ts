import { useUiStore } from '../stores/uiStore'
import { errorMessage } from '../utils/errors'

export function useNotices() {
  const ui = useUiStore()

  function fail(error: unknown) {
    ui.error = errorMessage(error)
  }

  async function attempt<Result>(task: () => Promise<Result>) {
    try {
      return await task()
    } catch (error) {
      fail(error)
      throw error
    }
  }

  return { fail, attempt }
}
