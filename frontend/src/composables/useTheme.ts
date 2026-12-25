import { useUiStore } from '../stores/uiStore'
import type { Theme } from '../types/layout'

export function useTheme() {
  const ui = useUiStore()

  function setTheme(theme: Theme) {
    ui.theme = theme
    if (theme === 'system') delete document.documentElement.dataset.theme
    else document.documentElement.dataset.theme = theme
  }

  return { setTheme }
}
