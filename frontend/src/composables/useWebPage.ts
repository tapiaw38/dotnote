import { webPageService } from '../services/webpage/webPageService'
import { useUiStore } from '../stores/uiStore'
import { errorMessage } from '../utils/errors'

export function useWebPage() {
  const ui = useUiStore()

  async function request<T>(run: () => Promise<T>): Promise<T | null> {
    try {
      return await run()
    } catch (error) {
      ui.error = errorMessage(error)
      return null
    }
  }

  return {
    title: (url: string) => request(() => webPageService.title(url)),
    snippet: (url: string) => request(() => webPageService.snippet(url)),
  }
}
