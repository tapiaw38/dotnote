import { Compartment, type Extension } from '@codemirror/state'
import type { EditorView } from '@codemirror/view'
import type { EditorCallbacks, EditorSession } from './editor.types'
import { installVimClipboard } from './vimClipboard'
import { installMappedEx } from './vimEx'
import { createVimExHandler } from './vimExPanel'
import { createLeaveToVim } from './vimLeave'
import { installVimMappings } from './vimMappings'
import { createVimIndicator } from './vimIndicator'

export function createVimController(
  session: EditorSession,
  vimEx: EditorCallbacks['vimEx'],
) {
  const slot = new Compartment()
  let enabled = false
  let relative = false
  let extension: Extension = []
  let clipboardEnabled = true
  let clipboard: ReturnType<typeof installVimClipboard> | undefined
  let generation = 0
  let mappings = ''
  let removeMappings: (() => void) | undefined
  let removeMappedEx: (() => void) | undefined
  let vimModule: typeof import('@replit/codemirror-vim') | undefined
  const indicator = createVimIndicator(() => vimModule)

  const commands = (view: EditorView) =>
    enabled && !vimModule?.getCM(view)?.state.vim?.insertMode
  const leaveToVim = createLeaveToVim(commands)
  const handleVimEx = createVimExHandler(() => enabled, vimEx)

  function enable(
    view: EditorView,
    module: typeof import('@replit/codemirror-vim'),
  ) {
    view.dom.addEventListener('keydown', handleVimEx, true)
    vimModule = module
    removeMappedEx = installMappedEx(module, vimEx)
    removeMappings = installVimMappings(module.Vim, mappings)
    clipboard = installVimClipboard(
      module,
      view,
      () => clipboardEnabled,
      () => session.activeId,
    )
    extension = [clipboard.extension, module.vim()]
    enabled = true
    view.dispatch({ effects: slot.reconfigure(extension) })
    indicator.attach(view)
    indicator.watch(view)
  }

  function disable(view: EditorView) {
    view.dom.removeEventListener('keydown', handleVimEx, true)
    removeMappedEx?.()
    removeMappedEx = undefined
    removeMappings?.()
    removeMappings = undefined
    vimModule = undefined
    clipboard?.dispose()
    clipboard = undefined
    enabled = false
    extension = []
    view.dispatch({ effects: slot.reconfigure([]) })
    indicator.hide()
  }

  return {
    commands,
    leaveToVim,
    enabled: () => enabled,
    relative: () => relative,
    extension: () => slot.of(extension),
    watchMode: indicator.watch,
    async set(
      view: EditorView,
      next: boolean,
      nextRelative: boolean,
      applied: () => void,
    ) {
      relative = nextRelative
      const current = ++generation
      if (next) {
        const module = await import('@replit/codemirror-vim')
        if (current !== generation) return
        if (!enabled) enable(view, module)
      } else if (enabled) {
        disable(view)
      }
      applied()
    },
    setPreferences(nextClipboard: boolean, nextMappings: string) {
      clipboardEnabled = nextClipboard
      if (mappings === nextMappings) return
      mappings = nextMappings
      removeMappings?.()
      removeMappings =
        enabled && vimModule
          ? installVimMappings(vimModule.Vim, mappings)
          : undefined
    },
    destroy(view: EditorView) {
      generation++
      removeMappedEx?.()
      removeMappings?.()
      clipboard?.dispose()
      view.dom.removeEventListener('keydown', handleVimEx, true)
      indicator.remove()
    },
  }
}
