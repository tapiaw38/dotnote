import type { ShortcutBinding, ShortcutContext } from '../../types/editor'
import { normalizeCombo, splitKeys } from '../../utils/shortcutKeys'
import type { useCommands } from '../useCommands'
import type { useSettings } from '../useSettings'

type Deps = {
  shortcuts: ReturnType<typeof useSettings>['shortcuts']
  run: ReturnType<typeof useCommands>['run']
  execute: (id: string) => boolean
}

const sequenceTimeout = 1000

export function useShortcutSequences(deps: Deps) {
  const { shortcuts, run, execute } = deps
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

  function handleSequence(event: KeyboardEvent) {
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

  return { handleSequence, cleared }
}
