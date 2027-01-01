import { nextTick, watch, type ShallowRef, type UnwrapNestedRefs } from 'vue'
import type { MarkdownEditor } from '../../editor/editor.types'
import type { useUiStore } from '../../stores/uiStore'
import type { useAi } from '../useAi'
import type { useEditorSettings } from '../useEditorSettings'
import type { useFolderSync } from '../useFolderSync'
import type { useLibrary } from '../useLibrary'
import type { useNoteSave } from '../useNoteSave'
import type { useNoteList } from '../useNoteList'
import { usePlatform } from '../usePlatform'

type Library = UnwrapNestedRefs<
  ReturnType<typeof useLibrary> &
    ReturnType<typeof useNoteSave> &
    ReturnType<typeof useNoteList>
>

type Deps = {
  library: Library
  settings: UnwrapNestedRefs<ReturnType<typeof useEditorSettings>>
  ai: UnwrapNestedRefs<ReturnType<typeof useAi>>
  sync: UnwrapNestedRefs<ReturnType<typeof useFolderSync>>
  ui: ReturnType<typeof useUiStore>
  editor: ShallowRef<MarkdownEditor | null>
  revealAgentChanges: (jump?: boolean) => void
}

export function useEditorWatchers(deps: Deps) {
  const { library, settings, ai, sync, ui, editor, revealAgentChanges } = deps
  const { isMobile } = usePlatform()

  watch(
    () => library.noteId,
    (id) => {
      const pending = editor.value?.pendingChanges()
      if (pending && pending.id !== id)
        ui.rememberAgentChange(pending.id, pending.previous)
      editor.value?.setNote(id, library.selectedNote?.body)
      revealAgentChanges(true)
    },
  )
  watch(
    () => sync.linkKey,
    () => editor.value?.refreshImages(),
  )
  watch(
    () => ai.suggestionsOn,
    (enabled) => editor.value?.setSuggestions(enabled),
  )
  watch(
    () => settings.settings.hideAgentChanges,
    (hidden) => {
      if (!hidden) return
      ui.forgetAgentChanges()
      editor.value?.clearChanges()
    },
  )
  watch(
    () => ui.editorFocus,
    () => {
      if (!isMobile) editor.value?.focus()
    },
  )
  watch(
    () => ui.editorReload,
    () => {
      const note = library.selectedNote
      if (!note) return
      if (!editor.value?.applyRemote(note.id, note.body))
        editor.value?.setNote(note.id, note.body, true)
      revealAgentChanges()
    },
  )
  watch(
    () => ui.view,
    () => void nextTick(() => revealAgentChanges()),
  )
  watch(
    () => settings.settings,
    (value) => editor.value?.setPreferences(value),
    { deep: true },
  )
  watch(
    () => settings.lineNumbers,
    (value) => editor.value?.setLineNumbers(value),
  )
  watch(
    () =>
      [
        settings.settings.vimMode,
        settings.settings.vimRelativeLineNumbers,
      ] as const,
    ([vimMode, relative]) => {
      void editor.value?.setVim(vimMode, relative)
    },
  )
}
