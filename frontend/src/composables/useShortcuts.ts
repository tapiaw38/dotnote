import { onBeforeUnmount, onMounted } from 'vue'
import { useUiStore } from '../stores/uiStore'
import { useCommands } from './useCommands'
import { useSettings } from './useSettings'
import type { ShortcutBinding, ShortcutContext } from '../types/editor'
import { normalizeCombo, splitKeys } from '../utils/shortcutKeys'

const commandOf: Record<string, string> = {
  newNote: 'newNote',
  templates: 'templates',
  quick: 'quick',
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

const sequenceTimeout = 1000

export function useShortcuts() {
  const ui = useUiStore()
  const { settings, shortcuts } = useSettings()
  const { run } = useCommands()
  let pending = ''
  let pendingTimer: ReturnType<typeof setTimeout> | undefined

  const cleared = () => {
    pending = ''
    clearTimeout(pendingTimer)
    pendingTimer = undefined
  }

  function bindings(): { id: string; binding: ShortcutBinding }[] {
    return Object.entries(shortcuts.value).map(([id, value]) => ({
      id,
      binding:
        typeof value === 'string' ? { context: 'global', keys: value } : value,
    }))
  }

  function activeContexts(event: KeyboardEvent): ShortcutContext[] {
    const target = event.target as Element | null
    const contexts: ShortcutContext[] = ['global']
    if (target?.closest?.('.cm-editor')) contexts.push('editor')
    if (target?.closest?.('.list-pane')) contexts.push('noteList')
    return contexts
  }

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

  function vimScrolls(target: Element | null) {
    if (!settings.value.vimMode || !target) return false
    if (target.id === 'preview') return true
    const mode = target
      .closest('.cm-editor')
      ?.querySelector<HTMLElement>('.vim-mode-indicator')?.dataset.vimMode
    return mode === 'normal' || mode === 'visual'
  }

  function onKeyDown(event: KeyboardEvent) {
    if (document.querySelector('dialog[open]') || event.isComposing) {
      cleared()
      return
    }
    if (event.key === 'Escape' && ui.distractionFree) {
      if (document.querySelector('.cm-tooltip-autocomplete')) return
      event.preventDefault()
      ui.toggleDistractionFree()
      return
    }
    if (event.altKey && !event.ctrlKey && !event.shiftKey && !event.metaKey) {
      if (event.key === 'ArrowLeft' || event.key === 'ArrowRight') {
        event.preventDefault()
        void run(event.key === 'ArrowLeft' ? 'back' : 'forward')
      }
      return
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
      return
    }
    if (
      !event.altKey &&
      !event.metaKey &&
      event.ctrlKey &&
      !event.shiftKey &&
      event.key.toLowerCase() === 'd'
    ) {
      if (vimScrolls(event.target as Element | null)) return
      event.preventDefault()
      event.stopPropagation()
      void run('duplicate')
      return
    }
    if (event.ctrlKey && event.shiftKey && event.key.toUpperCase() === 'W') {
      event.preventDefault()
      ui.toggleDistractionFree()
      return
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
      return
    }
    const combo = normalizeCombo(event, Boolean(pending))
    if (!combo) {
      cleared()
      return
    }
    const contexts = activeContexts(event)
    const all = bindings().filter(({ binding }) =>
      contexts.includes(binding.context),
    )
    const sequence = pending ? `${pending} ${combo}` : combo
    const exact = all.find(({ binding }) => {
      const keys = splitKeys(binding.keys).join(' ')
      return keys === sequence
    })
    const prefix = all.some(({ binding }) => {
      const keys = splitKeys(binding.keys).join(' ')
      return keys.startsWith(sequence + ' ')
    })
    const previousExact = pending
      ? all.find(({ binding }) => splitKeys(binding.keys).join(' ') === pending)
      : undefined
    if (exact && !prefix) {
      cleared()
      event.preventDefault()
      event.stopPropagation()
      execute(exact.id)
      return
    }
    if (prefix) {
      pending = sequence
      clearTimeout(pendingTimer)
      pendingTimer = setTimeout(() => {
        if (
          pending &&
          all.some(
            ({ binding }) => splitKeys(binding.keys).join(' ') === pending,
          )
        ) {
          const id = pending
          pending = ''
          pendingTimer = undefined
          execute(id)
        } else {
          cleared()
        }
      }, sequenceTimeout)
      event.preventDefault()
      event.stopPropagation()
      return
    }
    if (previousExact && pending) {
      cleared()
      event.preventDefault()
      event.stopPropagation()
      execute(previousExact.id)
      return
    }
    cleared()
    if (exact) {
      event.preventDefault()
      event.stopPropagation()
      execute(exact.id)
    } else if (combo === 'Ctrl+Shift+T') {
      event.preventDefault()
      event.stopPropagation()
      void run('tableToolbar')
    }
  }

  onMounted(() => document.addEventListener('keydown', onKeyDown, true))
  onBeforeUnmount(() => {
    cleared()
    document.removeEventListener('keydown', onKeyDown, true)
  })
}
