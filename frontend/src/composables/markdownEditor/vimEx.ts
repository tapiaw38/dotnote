import { nextTick, type ShallowRef, type UnwrapNestedRefs } from 'vue'
import type { MarkdownEditor } from '../../editor/editor.types'
import { commandRegistry } from '../../menus/commands'
import type { useUiStore } from '../../stores/uiStore'
import { errorMessage } from '../../utils/errors'
import type { useCommands } from '../useCommands'
import type { useLibrary } from '../useLibrary'
import type { useNoteSave } from '../useNoteSave'
import type { useNoteList } from '../useNoteList'

type Library = UnwrapNestedRefs<
  ReturnType<typeof useLibrary> &
    ReturnType<typeof useNoteSave> &
    ReturnType<typeof useNoteList>
>

type Deps = {
  library: Library
  ui: ReturnType<typeof useUiStore>
  editor: ShallowRef<MarkdownEditor | null>
  run: ReturnType<typeof useCommands>['run']
}

export function useVimEx(deps: Deps) {
  const { library, ui, editor, run } = deps

  return (command: string, args: string) => {
    if (command === 'w' || command === 'write') {
      void library
        .flushSave()
        .then(() => {
          if (library.saveStatus === 'failed')
            ui.error ||= 'Could not save note.'
        })
        .catch((error) => {
          ui.error = errorMessage(error)
        })
    } else if (command === 'n' || command === 'next' || command === 'prev') {
      const ids = library.scopedNotes.map((note) => note.id)
      const index = ids.indexOf(library.noteId ?? '')
      const next = ids[index + (command === 'prev' ? -1 : 1)]
      if (next) void library.revealNote(next)
    } else if (command === 'p' || command === 'preview') {
      ui.view = ui.view === 'preview' ? 'edit' : 'preview'
      void nextTick(() => {
        if (ui.view === 'preview')
          document.querySelector<HTMLElement>('#preview')?.focus()
        else editor.value?.focus()
      })
    } else if (command === 'side' || command === 'side-by-side') {
      ui.view = ui.view === 'split' ? 'edit' : 'split'
    } else if (command === 'cmd') {
      const id = args.trim()
      if (commandRegistry.some((item) => item.id === id)) void run(id)
      else ui.notify(`Unknown command: ${id}`, 'info')
    }
  }
}
