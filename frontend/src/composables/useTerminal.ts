import { storeToRefs } from 'pinia'
import { terminalService } from '../services/terminal/terminalService'
import { useTerminalStore } from '../stores/terminalStore'
import { useUiStore } from '../stores/uiStore'
import { errorMessage } from '../utils/errors'

export function useTerminal() {
  const store = useTerminalStore(terminalService)()
  const ui = useUiStore()
  const { enabled, busy } = storeToRefs(store)

  async function load() {
    try {
      await store.load()
    } catch (error) {
      ui.error = errorMessage(error)
    }
  }

  async function configure(value: boolean) {
    try {
      await store.configure(value)
    } catch (error) {
      ui.error = errorMessage(error)
    }
  }

  return { enabled, busy, load, configure }
}
