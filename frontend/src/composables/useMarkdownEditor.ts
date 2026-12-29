import { useLibrary } from './useLibrary'
import { useNoteSave } from './useNoteSave'
import { useNoteList } from './useNoteList'
import { useEditorSettings } from './useEditorSettings'
import { useAi } from './useAi'
import { useFolderSync } from './useFolderSync'
import {
  onBeforeUnmount,
  onMounted,
  ref,
  shallowRef,
  type Ref,
  reactive,
} from 'vue'
import { createMarkdownEditor } from '../editor/markdownEditor'
import type { FormatKind, MarkdownEditor } from '../editor/editor.types'
import { registerEditorBridge, useCommands } from './useCommands'
import { aiService } from '../services/ai/aiService'
import { useUiStore } from '../stores/uiStore'
import { noteLinkText } from '../utils/noteLinks'
import { useWebPage } from './useWebPage'
import { useVimEx } from './markdownEditor/vimEx'
import { useAutocompleteSource } from './markdownEditor/autocompleteSource'
import { useEditorBridge } from './markdownEditor/editorBridge'
import { useEditorWatchers } from './markdownEditor/editorWatchers'

export function useMarkdownEditor(host: Ref<HTMLElement | null>) {
  const library = reactive({
    ...useLibrary(),
    ...useNoteSave(),
    ...useNoteList(),
  })
  const settings = reactive(useEditorSettings())
  const ui = useUiStore()
  const ai = reactive(useAi())
  const sync = reactive(useFolderSync())
  const { run } = useCommands()
  const webPage = useWebPage()
  const editor = shallowRef<MarkdownEditor | null>(null)
  const zoom = ref<{ src: string; alt: string } | null>(null)

  function revealAgentChanges(jump = false) {
    const id = library.noteId
    if (!id || !editor.value || ui.view === 'preview') return
    const previous = ui.agentChanges[id]
    if (previous === undefined) return
    if (settings.settings.hideAgentChanges) return ui.forgetAgentChange(id)
    editor.value.showChanges(previous, jump)
    ui.forgetAgentChange(id)
  }

  onMounted(() => {
    if (!host.value) return
    const created = createMarkdownEditor(host.value, {
      suggestions: {
        suggest: (context) => aiService.suggest(context),
        title: () => library.selectedNote?.title ?? '',
        linkedNoteId: () => (ai.linkedContextOn ? library.noteId : null),
        cancel: (id) => aiService.cancelSuggestion(id),
      },
      editWithAI: () => void run('inlineAi'),
      vimEx: useVimEx({ library, ui, editor, run }),
      resolveNoteLink: (id) => {
        const note = library.allNotes.find((item) => item.id === id)
        return note ? noteLinkText(note) : null
      },
      pasteLinks: webPage,
      openImage: (src, alt) => {
        zoom.value = { src, alt }
      },
      autocomplete: useAutocompleteSource(library),
      change: (id, body) => {
        if (library.noteId === id) library.editBody(id, body)
      },
    })
    editor.value = created
    useEditorBridge(created)
    created.setPreferences(settings.settings)
    created.setLineNumbers(settings.lineNumbers)
    created.setSuggestions(ai.suggestionsOn)
    if (settings.settings.vimMode)
      void created.setVim(true, settings.settings.vimRelativeLineNumbers)
    created.setNote(library.noteId, library.selectedNote?.body)
    revealAgentChanges(true)
  })

  onBeforeUnmount(() => {
    registerEditorBridge(null)
    editor.value?.destroy()
  })

  useEditorWatchers({
    library,
    settings,
    ai,
    sync,
    ui,
    editor,
    revealAgentChanges,
  })

  return {
    focus: () => editor.value?.focus(),
    format: (kind: FormatKind) => editor.value?.format(kind),
    zoom,
  }
}
