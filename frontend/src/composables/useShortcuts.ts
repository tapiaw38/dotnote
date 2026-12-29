import { onBeforeUnmount, onMounted } from 'vue'
import { useUiStore } from '../stores/uiStore'
import { useCommands } from './useCommands'
import { useSettings } from './useSettings'
import { useReservedKeys } from './shortcuts/reservedKeys'
import { useShortcutSequences } from './shortcuts/sequences'

const commandOf: Record<string, string> = {
  newNote: 'newNote',
  templates: 'templates',
  quick: 'quick',
  goToNotebook: 'goToNotebook',
  settings: 'settings',
  preview: 'preview',
  split: 'split',
  sidebar: 'sidebar',
  focus: 'focus',
  search: 'search',
  selectNextOccurrence: 'selectNextOccurrence',
  selectAllOccurrences: 'selectAllOccurrences',
  reviewProposals: 'reviewProposals',
}

export function useShortcuts() {
  const ui = useUiStore()
  const { settings, shortcuts } = useSettings()
  const { run } = useCommands()

  function execute(id: string) {
    const command = commandOf[id]
    if (!command) return false
    if (command === 'search') {
      ui.focus = false
      ui.focusSearch++
      return true
    }
    void run(command)
    return true
  }

  const { handleSequence, cleared } = useShortcutSequences({
    shortcuts,
    run,
    execute,
  })
  const { handleReserved } = useReservedKeys({ ui, settings, run, cleared })

  function onKeyDown(event: KeyboardEvent) {
    if (document.querySelector('dialog[open]') || event.isComposing) {
      cleared()
      return
    }
    if (!handleReserved(event)) handleSequence(event)
  }

  onMounted(() => document.addEventListener('keydown', onKeyDown, true))
  onBeforeUnmount(() => {
    cleared()
    document.removeEventListener('keydown', onKeyDown, true)
  })
}
