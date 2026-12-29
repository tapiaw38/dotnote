import type { useUiStore } from '../../stores/uiStore'
import type { useCommands } from '../useCommands'
import type { useSettings } from '../useSettings'

type Deps = {
  ui: ReturnType<typeof useUiStore>
  settings: ReturnType<typeof useSettings>['settings']
  run: ReturnType<typeof useCommands>['run']
  cleared: () => void
}

export function useReservedKeys(deps: Deps) {
  const { ui, settings, run, cleared } = deps

  function vimScrolls(target: Element | null) {
    if (!settings.value.vimMode || !target) return false
    if (target.id === 'preview') return true
    const mode = target
      .closest('.cm-editor')
      ?.querySelector<HTMLElement>('.vim-mode-indicator')?.dataset.vimMode
    return mode === 'normal' || mode === 'visual'
  }

  function handleReserved(event: KeyboardEvent) {
    if (event.key === 'Escape' && ui.distractionFree) {
      if (document.querySelector('.cm-tooltip-autocomplete')) return true
      event.preventDefault()
      ui.toggleDistractionFree()
      return true
    }
    if (event.altKey && !event.ctrlKey && !event.shiftKey && !event.metaKey) {
      if (event.key === 'ArrowLeft' || event.key === 'ArrowRight') {
        event.preventDefault()
        void run(event.key === 'ArrowLeft' ? 'back' : 'forward')
      }
      return true
    }
    if (
      event.key === 'Enter' &&
      event.ctrlKey &&
      !event.altKey &&
      !event.shiftKey &&
      !event.metaKey &&
      (event.target as Element | null)?.closest?.('.cm-editor')
    ) {
      event.preventDefault()
      void run('inlineAi')
      return true
    }
    if (
      !event.altKey &&
      !event.metaKey &&
      event.ctrlKey &&
      !event.shiftKey &&
      event.key.toLowerCase() === 'd'
    ) {
      if (vimScrolls(event.target as Element | null)) return true
      event.preventDefault()
      event.stopPropagation()
      void run('duplicate')
      return true
    }
    if (event.ctrlKey && event.shiftKey && event.key.toUpperCase() === 'W') {
      event.preventDefault()
      ui.toggleDistractionFree()
      return true
    }
    const activeElement = document.activeElement
    const eventTarget = event.target as Element | null
    if (
      event.ctrlKey &&
      !event.shiftKey &&
      event.key.toLowerCase() === 'f' &&
      (activeElement?.closest?.('#preview, .preview-side, .preview-find-bar') ||
        eventTarget?.closest?.('#preview, .preview-side, .preview-find-bar'))
    ) {
      cleared()
      return true
    }
    return false
  }

  return { handleReserved }
}
